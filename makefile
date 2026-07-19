

PATH_MIGRATION := ./internal/database/migrations
APP_NAME := flowtime


.PHONY: help create-migration app linter build

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-16s\033[0m %s\n", $$1, $$2}'


create-migration: ## Cria um novo arquivo de migração no diretório especificado
	@echo "Creating migration file..."
	@goose -dir $(PATH_MIGRATION) create alterar_nome sql

app: ## Roda a aplicação
	@echo "Running the application..."
	@go run cmd/server/main.go

linter: ## Roda o linter
	@echo "Running linter..."
	@golangci-lint run


BUILD_DIR := ./build

build: ## Compila a aplicação
	@echo "Building the application..."
	@mkdir -p $(BUILD_DIR)
	@go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME) cmd/server/main.go


ENGINE := docker compose
COMPOSE_FILE_PATH := compose.yml

deploy: _build_imagem _start_containers ## Faz o deploy da aplicação em containers Docker | Podman

_build_imagem:
	@echo "Gerando imagem do container..."
	$(ENGINE) -f $(COMPOSE_FILE_PATH) build

_start_containers:
	@echo "Iniciando container..."
	$(ENGINE) -f $(COMPOSE_FILE_PATH) down
	$(ENGINE) -f $(COMPOSE_FILE_PATH) up --remove-orphans -d
	@echo "Containers iniciados com sucesso."
