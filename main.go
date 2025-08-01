package main

import (
	"os"
)

func main() {
	// Execute the root command defined in the cmd package
	if err := Execute(); err != nil {
		// Cobra already prints errors to stderr, so we just exit
		os.Exit(1)
	}
}
