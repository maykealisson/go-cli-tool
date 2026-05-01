package cli

import (
	"fmt"

	"github.com/go-cli-tool/internal/config"
)

// RemoteExecutor define a interface para execução remota
type RemoteExecutor interface {
	ExecuteCommand(cmd string) error
}

type SSHCommand struct {
	Config   *config.Config
	Executor RemoteExecutor
}

func NewSSHCommand(cfg *config.Config, executor RemoteExecutor) *SSHCommand {
	return &SSHCommand{
		Config:   cfg,
		Executor: executor,
	}
}

func (c *SSHCommand) Execute() error {
	if c.Config.SSHPassword == "" {
		return fmt.Errorf("❌ Erro: --ssh-password é obrigatório com --ssh-cmd")
	}

	return c.Executor.ExecuteCommand(c.Config.ExecuteSSH)
}
