.PHONY: all build run test clean deps help

# Nome do binário
APP_NAME=transactions-validate
# Caminho do arquivo principal
CMD_PATH=cmd/main.go
# Diretório de build
BUILD_DIR=bin

# Comando padrão ao rodar apenas 'make'
all: deps test build

help: ## Mostra os comandos disponíveis
	@echo "Comandos disponíveis:"
	@echo "  make run    - Roda a aplicação (go run)"
	@echo "  make test   - Roda todos os testes unitários"
	@echo "  make build  - Compila o binário para a pasta $(BUILD_DIR)"
	@echo "  make clean  - Remove a pasta $(BUILD_DIR) e arquivos temporários"
	@echo "  make deps   - Atualiza/Limpa dependências (go mod tidy)"

deps: ## Atualiza dependências
	go mod tidy

test: ## Roda os testes
	go test ./internal/services/... -v

build: ## Compila o projeto
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) $(CMD_PATH)
	@echo "Build completo! Binário em: $(BUILD_DIR)/$(APP_NAME)"

run: ## Roda a aplicação
	go run $(CMD_PATH)

clean: ## Limpa arquivos de build
	rm -rf $(BUILD_DIR)
