// Command ffmpai turns a natural-language request into an ffmpeg script via a
// preconfigured LLM, runs it through safety checks, and executes it.
package main

import (
	"fmt"
	"os"

	"github.com/liquidcity/ffmpai/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
