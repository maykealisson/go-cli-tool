package ssh

import (
	"fmt"
	"io"

	"golang.org/x/crypto/ssh"
)

type SSHClient struct {
	host     string
	user     string
	port     int
	password string
	stdout   io.Writer
	stderr   io.Writer
}

// Constructor para SSHClient com Inversão de Dependência
func NewSSHClient(host, user string, port int, password string, stdout, stderr io.Writer) (*SSHClient, error) {
	if host == "" {
		return nil, fmt.Errorf("host não pode ser vazio")
	}
	if user == "" {
		return nil, fmt.Errorf("user não pode ser vazio")
	}

	return &SSHClient{
		host:     host,
		user:     user,
		port:     port,
		password: password,
		stdout:   stdout,
		stderr:   stderr,
	}, nil
}

// Método para conectar e executar comando
func (c *SSHClient) ExecuteCommand(cmd string) error {
	config := &ssh.ClientConfig{
		User: c.user,
		Auth: []ssh.AuthMethod{
			ssh.Password(c.password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // ⚠️ Apenas para teste!
	}

	addr := fmt.Sprintf("%s:%d", c.host, c.port)
	fmt.Fprintf(c.stdout, "🔗 Conectando a %s@%s...\n", c.user, c.host)

	client, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		return fmt.Errorf("erro ao conectar: %v", err)
	}
	defer client.Close()

	fmt.Fprintln(c.stdout, "✅ Conectado!")
	fmt.Fprintf(c.stdout, "🚀 Executando: %s\n", cmd)

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("erro ao criar sessão: %v", err)
	}
	defer session.Close()

	// Conecta stdout/stderr aos writers injetados
	session.Stdout = c.stdout
	session.Stderr = c.stderr

	return session.Run(cmd)
}
