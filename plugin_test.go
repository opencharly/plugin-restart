package restart

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// fakeCore is the host side of the two rows the command asks for: `project` and `transition`.
type fakeCore struct {
	pb.UnimplementedCharlyServer
	fail  string // the target state whose transition fails
	calls []string
}

func (f *fakeCore) Project(_ context.Context, in *pb.ProjectInput) (*pb.ProjectOutput, error) {
	var req struct {
		Identity string `json:"identity"`
	}
	if err := json.Unmarshal(in.GetProject(), &req); err != nil {
		return nil, err
	}
	if req.Identity != "web" {
		return nil, status.Errorf(codes.PermissionDenied, "no node is named %q", req.Identity)
	}
	out, err := json.Marshal(spec.Resolved{Kind: "pod", Digest: spec.Digest("sha256:" + strings.Repeat("a", 64))})
	return &pb.ProjectOutput{Project: out}, err
}

func (f *fakeCore) Transition(_ context.Context, in *pb.TransitionInput) (*pb.TransitionOutput, error) {
	var req spec.TransitionRequest
	if err := json.Unmarshal(in.GetTransition(), &req); err != nil {
		return nil, err
	}
	f.calls = append(f.calls, string(req.Identity)+" "+req.To)
	if req.To == f.fail {
		return nil, status.Error(codes.Unavailable, "the container did not reach "+req.To)
	}
	return &pb.TransitionOutput{Transition: []byte(`{}`)}, nil
}

func serve(t *testing.T, srv pb.CharlyServer) pb.CharlyClient {
	t.Helper()
	l := bufconn.Listen(1 << 20)
	s := grpc.NewServer()
	pb.RegisterCharlyServer(s, srv)
	go func() { _ = s.Serve(l) }()
	t.Cleanup(s.Stop)
	conn, err := grpc.NewClient("passthrough:///p", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return l.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return pb.NewCharlyClient(conn)
}

// hosted gives a served command the host's executor, as core does for a built-in plugin.
type hosted struct {
	pb.CharlyServer
	ctx context.Context
}

type ctxRun struct {
	pb.Charly_RunServer
	ctx context.Context
}

func (c ctxRun) Context() context.Context { return c.ctx }

func (h hosted) Run(s pb.Charly_RunServer) error { return h.CharlyServer.Run(ctxRun{s, h.ctx}) }

// run sends one #RunInput, as core does, and returns the exit status and stderr.
func run(t *testing.T, core *fakeCore, input string) (int, string, error) {
	t.Helper()
	exec := sdk.NewInProcExecutor(serve(t, core), "")
	client := serve(t, hosted{NewServer(), sdk.ContextWithExecutor(context.Background(), exec)})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	stream, err := client.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	id := strings.Repeat("a", 32)
	header := `{"call_id":"` + id + `","key":"subcommand:restart","project":"sha256:` + strings.Repeat("b", 64) + `","deadline":"1m"}`
	if err := stream.Send(&pb.TerminalFrame{HeaderJson: []byte(header), CallId: id, InputJson: []byte(input)}); err != nil {
		t.Fatal(err)
	}
	if err := stream.CloseSend(); err != nil {
		t.Fatal(err)
	}
	var stderr string
	exit := 0
	for {
		frame, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return exit, stderr, nil
		}
		if err != nil {
			return exit, stderr, err
		}
		var m struct {
			Chunk *struct {
				Stream string `json:"stream"`
				Data   []byte `json:"data"`
			} `json:"chunk"`
			Exit *struct {
				Status int `json:"exit_status"`
			} `json:"exit"`
		}
		if err := json.Unmarshal(frame.GetStreamJson(), &m); err != nil {
			t.Fatal(err)
		}
		if m.Chunk != nil && m.Chunk.Stream == "stderr" {
			stderr += string(m.Chunk.Data)
		}
		if m.Exit != nil {
			exit = m.Exit.Status
		}
	}
}

const restartWeb = `{"directory":"/tmp","format":"text","config":{"deployment":"web"}}`

func TestRestartStopsThenStarts(t *testing.T) {
	core := &fakeCore{}
	exit, stderr, err := run(t, core, restartWeb)
	if err != nil || exit != 0 {
		t.Fatalf("exit %d, %q, %v", exit, stderr, err)
	}
	if want := []string{"web stopped", "web running"}; !slices.Equal(core.calls, want) {
		t.Errorf("core was asked %v, want %v", core.calls, want)
	}
}

func TestAFailedStopStartsNothing(t *testing.T) {
	core := &fakeCore{fail: "stopped"}
	exit, stderr, err := run(t, core, restartWeb)
	if err != nil || exit != 1 || !strings.Contains(stderr, "did not reach stopped") {
		t.Fatalf("exit %d, %q, %v", exit, stderr, err)
	}
	if want := []string{"web stopped"}; !slices.Equal(core.calls, want) {
		t.Errorf("core was asked %v, want %v", core.calls, want)
	}
}

func TestAFailedStartIsReported(t *testing.T) {
	core := &fakeCore{fail: "running"}
	exit, stderr, err := run(t, core, restartWeb)
	if err != nil || exit != 1 || !strings.Contains(stderr, "did not reach running") {
		t.Fatalf("exit %d, %q, %v", exit, stderr, err)
	}
}

func TestAnUnknownDeploymentIsNotTransitioned(t *testing.T) {
	core := &fakeCore{}
	exit, stderr, err := run(t, core, `{"directory":"/tmp","format":"text","config":{"deployment":"nosuch"}}`)
	if err != nil || exit != 1 || !strings.Contains(stderr, "nosuch") {
		t.Fatalf("exit %d, %q, %v", exit, stderr, err)
	}
	if len(core.calls) != 0 {
		t.Errorf("core was asked %v", core.calls)
	}
}
