// Command constituents preserves the standalone CLI for existing scripts.
package main

import (
	"os"
	"strings"
	"wingmans/chopstick/internal/operator/cli"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	// The standalone command historically accepted sync flags without a verb.
	prefix := []string{"constituents"}
	if len(args) == 0 || (strings.HasPrefix(args[0], "-") && args[0] != "--help" && args[0] != "-h") {
		prefix = append(prefix, "sync")
	}

	return cli.Run(append(prefix, args...))
}
