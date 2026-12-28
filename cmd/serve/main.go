// Command serve is the plugin process: it serves the method table on the descriptors core hands it
// (D-PROTO-2). Direct invocation refuses, because the plugin has no CLI of its own.
package main

import (
	"fmt"
	"os"

	restart "github.com/opencharly/plugin-restart"
	"github.com/opencharly/spec/transport"
)

func main() {
	transport.Main(restart.NewServer(), func([]string) int {
		fmt.Fprintln(os.Stderr, "charly restart runs through charly: the plugin has no command of its own")
		return 2
	})
}
