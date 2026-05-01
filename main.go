package main

import (
	"fmt"
	"os"

	"github.com/go-cli-tool/internal/cli"
	"github.com/go-cli-tool/internal/config"
)

func main() {
	cfg, err := config.Parse()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao carregar configuração: %v\n", err)
		os.Exit(1)
	}

	if cfg.Version {
		fmt.Printf("brew-update-cli version %s\n", Version)
		os.Exit(0)
	}

	if err := cli.Run(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Erro fatal: %v\n", err)
		os.Exit(1)
	}
}
