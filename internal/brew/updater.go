package brew

import (
	"fmt"
	"os"
	"os/exec"
)

type BrewUpdater struct {
	verbose bool
}

// Método para criar uma nova instância
func NewBrewUpdater(verbose bool) *BrewUpdater {
	return &BrewUpdater{
		verbose: verbose,
	}
}

// Método para executar brew outdated
func (b *BrewUpdater) Outdated() error {
	fmt.Println("🔍 Verificando pacotes desatualizados...")
	cmd := exec.Command("brew", "outdated")
	cmd.Stdout = os.Stdout // ← Conecta direto ao terminal
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Método para executar brew update
func (b *BrewUpdater) Update() error {
	fmt.Println("📦 Atualizando lista de fórmulas...")
	cmd := exec.Command("brew", "update")
	cmd.Stdout = os.Stdout // ← Conecta direto ao terminal
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Método para executar brew upgrade
func (b *BrewUpdater) Upgrade() error {
	fmt.Println("⬆️  Fazendo upgrade dos pacotes...")
	cmd := exec.Command("brew", "upgrade")
	cmd.Stdout = os.Stdout // ← Conecta direto ao terminal
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
