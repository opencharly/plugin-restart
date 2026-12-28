package restart

import (
	"context"
	"fmt"

	"github.com/opencharly/plugin-restart/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/spec/spec"
)

// runRestart moves the deployment to `stopped` and then to `running` through core's `transition`
// (D-ROLE-7, D-DEP-12). Core holds the deployment's lock for the whole command (D-DEP-4). A stop that
// fails is returned, and nothing is started.
func runRestart(ctx context.Context, _ sdk.Command, a params.RestartArg) error {
	exec, err := sdk.ExecutorForInvoke(ctx, Module)
	if err != nil {
		return fmt.Errorf("reach the host service: %w", err)
	}
	resolved, err := exec.Project(ctx, string(a.Deployment))
	if err != nil {
		return err
	}
	key := "kind:" + string(resolved.Kind)
	for _, to := range []string{"stopped", "running"} {
		if err := exec.Transition(ctx, key, spec.TransitionRequest{Identity: a.Deployment, To: to}); err != nil {
			return err
		}
	}
	return nil
}
