package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/go-cli-tool/internal/brew"
)

type Config struct {
	verbose      bool
	skipOutdated bool
}

func parseFlags() *Config {
	// Define as flags (usando flag padrão de Go)
	version := flag.Bool("version", false, "Mostra versão")
	verbose := flag.Bool("verbose", false, "Modo verboso")
	skipOutdated := flag.Bool("skip-outdated", false, "Pula verificação de desatualizados")

	flag.Parse()

	// Se pedir versão, mostra e sai
	if *version {
		fmt.Printf("brew-update-cli version %s\n", Version)
		os.Exit(0) // ← Sai com sucesso (código 0)
	}

	return &Config{
		verbose:      *verbose,
		skipOutdated: *skipOutdated,
	}
}

func Run(config *Config) error {
	fmt.Println("🚀 Brew Update CLI")
	fmt.Println("==================\n")

	updater := brew.NewBrewUpdater(config.verbose)

	if !config.skipOutdated {
		fmt.Println("Passo 1/3: Verificando...\n")
		if err := updater.Outdated(); err != nil {
			fmt.Printf("❌ Erro no outdated: %v\n", err)
			return err
		}
	}

	fmt.Println("\nPasso 2/3: Atualizando...\n")
	if err := updater.Update(); err != nil {
		fmt.Printf("❌ Erro no update: %v\n", err)
		return err
	}

	fmt.Println("\nPasso 3/3: Fazendo upgrade...\n")
	if err := updater.Upgrade(); err != nil {
		fmt.Printf("❌ Erro no upgrade: %v\n", err)
		return err
	}

	fmt.Println("\n✅ Brew atualizado com sucesso!")
	return nil
}
