1. Criar binario executavel MAC
   go build -o go-cli-tool

2. Run com tag
   ./go-cli-tool --verbose

3. Build para múltiplas plataformas (cross-compilation)

# macOS (ARM64 - Apple Silicon)

GOOS=darwin GOARCH=arm64 go build -o go-cli-tool-darwin-arm64

# macOS (Intel)

GOOS=darwin GOARCH=amd64 go build -o go-cli-tool-darwin-amd64

# Linux

GOOS=linux GOARCH=amd64 go build -o go-cli-tool-linux-amd64

# Windows

GOOS=windows GOARCH=amd64 go build -o go-cli-tool-windows.exe
