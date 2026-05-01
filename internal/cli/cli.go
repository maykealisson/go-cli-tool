package cli

import (
	"fmt"
	"os"

	"github.com/go-cli-tool/internal/brew"
	"github.com/go-cli-tool/internal/config"
	"github.com/go-cli-tool/internal/ssh"
)

// Run decide qual comando executar com base na configuração
func Run(cfg *config.Config) error {
	fmt.Println("🚀 Go Tool CLI")
	fmt.Println("==================\n")

	var cmd Command

	if cfg.ExecuteSSH != "" {
		sshClient, err := ssh.NewSSHClient(cfg.SSHHost, cfg.SSHUser, cfg.SSHPort, cfg.SSHPassword, os.Stdout, os.Stderr)
		if err != nil {
			return fmt.Errorf("❌ Erro ao instanciar cliente SSH: %v", err)
		}
		cmd = NewSSHCommand(cfg, sshClient)
	} else {
		updater := brew.NewBrewUpdater(cfg.Verbose, os.Stdout, os.Stderr)
		cmd = NewBrewCommand(updater, cfg.SkipOutdated)
	}

	return cmd.Execute()
}
