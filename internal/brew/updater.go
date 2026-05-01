package brew

import (
	"fmt"
	"io"
	"os/exec"
)

type BrewUpdater struct {
	verbose bool
	stdout  io.Writer
	stderr  io.Writer
}

// Método para criar uma nova instância
func NewBrewUpdater(verbose bool, stdout, stderr io.Writer) *BrewUpdater {
	return &BrewUpdater{
		verbose: verbose,
		stdout:  stdout,
		stderr:  stderr,
	}
}

// Método para executar brew outdated
func (b *BrewUpdater) Outdated() error {
	fmt.Fprintln(b.stdout, "🔍 Verificando pacotes desatualizados...")
	cmd := exec.Command("brew", "outdated")
	cmd.Stdout = b.stdout
	cmd.Stderr = b.stderr
	return cmd.Run()
}

// Método para executar brew update
func (b *BrewUpdater) Update() error {
	fmt.Fprintln(b.stdout, "📦 Atualizando lista de fórmulas...")
	cmd := exec.Command("brew", "update")
	cmd.Stdout = b.stdout
	cmd.Stderr = b.stderr
	return cmd.Run()
}

// Método para executar brew upgrade
func (b *BrewUpdater) Upgrade() error {
	fmt.Fprintln(b.stdout, "⬆️  Fazendo upgrade dos pacotes...")
	cmd := exec.Command("brew", "upgrade")
	cmd.Stdout = b.stdout
	cmd.Stderr = b.stderr
	return cmd.Run()
}
