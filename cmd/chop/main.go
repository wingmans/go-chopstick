// Command chop manages the local Chop application and its data.
package main

import (
	"os"

	"wingman.com/chopstick/internal/operator/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
