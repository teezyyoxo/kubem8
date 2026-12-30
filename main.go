// Command kubem8 runs the unified CLI or one of its four traditional shortcuts.
package main

import (
	_ "embed"
	"os"

	"github.com/teezyyoxo/kubem8/internal/cli"
)

//go:embed completions/_kubem8
var completion string

func main() {
	os.Exit(cli.Run(os.Args, completion))
}
