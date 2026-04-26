package main

import (
	"fmt"
	"os"
)

func main() {
	config := parseFlags()

	if err := Run(config); err != nil {
		fmt.Fprintf(os.Stderr, "Erro fatal: %v\n", err)
		os.Exit(1)
	}
}
