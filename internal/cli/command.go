package cli

// Command define a interface para todos os comandos da CLI.
type Command interface {
	Execute() error
}
