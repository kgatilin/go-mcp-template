package main

import (
	"os"

	"mcp-server-template/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
