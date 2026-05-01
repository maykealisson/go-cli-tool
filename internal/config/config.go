package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	// Flags
	Version      bool
	Verbose      bool
	SkipOutdated bool
	SSHPassword  string
	ExecuteSSH   string

	// Env vars for SSH
	SSHHost string
	SSHUser string
	SSHPort int
}

func Parse() (*Config, error) {
	// Define as flags
	version := flag.Bool("version", false, "Mostra versão")
	verbose := flag.Bool("verbose", false, "Modo verboso")
	skipOutdated := flag.Bool("skip-outdated", false, "Pula verificação de desatualizados")
	sshPassword := flag.String("ssh-password", "", "Senha SSH para conectar ao servidor")
	executeSSH := flag.String("ssh-cmd", "", "Comando SSH para executar")

	flag.Parse()

	// Carrega env
	env, err := LoadEnv(".env")
	if err != nil && !os.IsNotExist(err) {
		// Ignora erro se o arquivo não existe, pois é opcional
		return nil, fmt.Errorf("erro ao ler .env: %v", err)
	}

	portStr := env["SSH_PORT"]
	var port int = 22
	if portStr != "" {
		p, err := strconv.Atoi(portStr)
		if err != nil {
			return nil, fmt.Errorf("SSH_PORT inválido: %v", err)
		}
		port = p
	}

	return &Config{
		Version:      *version,
		Verbose:      *verbose,
		SkipOutdated: *skipOutdated,
		SSHPassword:  *sshPassword,
		ExecuteSSH:   *executeSSH,
		SSHHost:      env["SSH_HOST"],
		SSHUser:      env["SSH_USER"],
		SSHPort:      port,
	}, nil
}

// Carrega variáveis do .env (parseamento manual)
func LoadEnv(filename string) (map[string]string, error) {
	env := make(map[string]string)

	content, err := os.ReadFile(filename)
	if err != nil {
		return env, err
	}

	lines := strings.Split(string(content), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Ignora comentários e linhas vazias
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			env[key] = value
		}
	}

	return env, nil
}
