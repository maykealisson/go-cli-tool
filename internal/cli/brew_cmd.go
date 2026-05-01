package cli

import (
	"fmt"
)

// Updater define a interface para atualizar pacotes
type Updater interface {
	Outdated() error
	Update() error
	Upgrade() error
}

type BrewCommand struct {
	Updater      Updater
	SkipOutdated bool
}

func NewBrewCommand(updater Updater, skipOutdated bool) *BrewCommand {
	return &BrewCommand{
		Updater:      updater,
		SkipOutdated: skipOutdated,
	}
}

func (c *BrewCommand) Execute() error {
	if !c.SkipOutdated {
		fmt.Println("Passo 1/3: Verificando...\n")
		if err := c.Updater.Outdated(); err != nil {
			return fmt.Errorf("erro no outdated: %v", err)
		}
	}

	fmt.Println("\nPasso 2/3: Atualizando...\n")
	if err := c.Updater.Update(); err != nil {
		return fmt.Errorf("erro no update: %v", err)
	}

	fmt.Println("\nPasso 3/3: Fazendo upgrade...\n")
	if err := c.Updater.Upgrade(); err != nil {
		return fmt.Errorf("erro no upgrade: %v", err)
	}

	fmt.Println("\n✅ Brew atualizado com sucesso!")
	return nil
}
