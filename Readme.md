# Go Tool CLI 🚀

Uma ferramenta de linha de comando (CLI) construída em Go para automatizar a atualização de pacotes do **Homebrew** e facilitar a execução de comandos remotos via **SSH**. Desenvolvida com foco em Clean Architecture e princípios SOLID.

## 🌟 Funcionalidades

1. **Atualizador do Homebrew (macOS):**
   - Verifica se há pacotes desatualizados (`brew outdated`).
   - Atualiza a lista de fórmulas local (`brew update`).
   - Faz o upgrade de todos os pacotes instalados (`brew upgrade`).

2. **Execução Remota via SSH:**
   - Conecta-se a servidores remotos utilizando autenticação por senha.
   - Permite enviar e executar comandos com os logs de saída voltando diretamente para o seu terminal local de forma simplificada.

---

## 🛠 Como Instalar e Compilar

Certifique-se de que tem o [Go](https://go.dev/) instalado.

### 1. Build Local Rápido
Compile o projeto para o seu sistema operacional local. Isso vai gerar um arquivo binário (neste exemplo, nomeado de `app`):
```bash
go build -o app
```

### 2. Cross-Compilation (Múltiplas Plataformas)
Você pode compilar o programa para outros sistemas operacionais:

```bash
# macOS (ARM64 - Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o go-cli-tool-darwin-arm64

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -o go-cli-tool-darwin-amd64

# Linux
GOOS=linux GOARCH=amd64 go build -o go-cli-tool-linux-amd64

# Windows
GOOS=windows GOARCH=amd64 go build -o go-cli-tool-windows.exe
```

---

## ⚙️ Configuração (.env)

Para usar a funcionalidade de SSH, a CLI busca pelas variáveis de conexão num arquivo chamado `.env` no mesmo diretório em que está sendo executada.

Crie um arquivo `.env` (ou renomeie o `.env-example`) com o seguinte conteúdo:

```ini
SSH_HOST=192.168.1.100
SSH_USER=root
SSH_PORT=22
```
> *Nota: O arquivo `.env` é lido de forma opcional. Se não for usar o SSH, ele não precisa existir.*

---

## 🚀 Como Usar a CLI

A CLI baseia-se na presença de **flags** para decidir qual módulo executar.

### Atualizador do Brew
Se você invocar o app sem flags SSH, ele rodará a automação do Homebrew:

```bash
# Roda as três etapas de atualização do Brew
./app

# Roda no modo verbose (logs detalhados)
./app --verbose

# Pula o passo 1 (verificação de outdated) e vai direto para Update/Upgrade
./app --skip-outdated
```

### Executor SSH
Para executar tarefas remotas, adicione a flag `--ssh-cmd` indicando qual comando executar e a flag obrigatória `--ssh-password`. As credenciais de acesso (`HOST`, `USER`, `PORT`) devem estar no arquivo `.env`.

```bash
# Executa um simples "ls -la" remoto
./app --ssh-cmd="ls -la" --ssh-password="senha_segura"

# Reiniciar o serviço NGINX remotamente
./app --ssh-cmd="sudo systemctl restart nginx" --ssh-password="senha_segura"
```

### Diversos
```bash
# Para consultar a versão atual da CLI
./app --version
```
