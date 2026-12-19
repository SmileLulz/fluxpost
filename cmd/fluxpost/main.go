package main

import (
	"fmt"
	"os"

	"github.com/SmileLulz/fluxpost/internal/cli"
)

var (
	version   = "dev" // Fallback version, do not change
	commit    = "unknown"
	buildDate = "unknown"
)

func main() {
	info := cli.BuildInfo{
		Version:   version,
		Commit:    commit,
		BuildDate: buildDate,
	}

	if err := cli.Execute(os.Args[1:], os.Stdout, info); err != nil {
		fmt.Fprintf(os.Stderr, "fluxpost: %v\n", err)
		os.Exit(1)
	}
}
