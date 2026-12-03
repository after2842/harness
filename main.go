package main

import (
	"harness/cmd"
	"os"
)

func main() {
	if err := cmd.Main(); err != nil {
		os.Exit(1)
	}
}
