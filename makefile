

PATH_MIGRATION := ./internal/database/migrations
APP_NAME := flowtime


.PHONY: help download create-migration app test linter vulncheck build deploy deploy-build deploy-start deploy-stop deploy-restart deploy-logs

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-16s\033[0m %s\n", $$1, $$2}'


create-migration: ## Cria um novo arquivo de migração no diretório especificado
	@echo "Creating migration file..."
	@goose -dir $(PATH_MIGRATION) create alterar_nome sql

download: ## Baixa as dependências do projeto
	@echo "Baixando dependências..."
	@go mod download

app: ## Roda a aplicação
	@echo "Running the application..."
	@go run cmd/server/main.go

test: ## Roda os testes
	@go test -race -cover ./...

linter: ## Roda o linter (golangci-lint v2)
	@echo "Running linter..."
	@golangci-lint run

vulncheck: ## Procura vulnerabilidades conhecidas no código e nas dependências
	@go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...


BUILD_DIR := ./build

build: ## Compila a aplicação
	@echo "Building the application..."
	@mkdir -p $(BUILD_DIR)
	@go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME) cmd/server/main.go


ENGINE := docker compose
COMPOSE_FILE_PATH := compose.yml

deploy: deploy-build deploy-stop deploy-start ## Build da imagem e sobe a aplicação em containers

deploy-build: ## Gera a imagem da aplicação
	@echo "Gerando imagem do container..."
	$(ENGINE) -f $(COMPOSE_FILE_PATH) build

deploy-start: ## Inicia os containers em segundo plano
	@echo "Iniciando container..."
	$(ENGINE) -f $(COMPOSE_FILE_PATH) up --remove-orphans -d
	@echo "Containers iniciados com sucesso."

deploy-stop: ## Para e remove os containers
	@echo "Parando containers..."
	$(ENGINE) -f $(COMPOSE_FILE_PATH) down
	@echo "Containers parados com sucesso."

deploy-restart: deploy-stop deploy-start ## Reinicia os containers

deploy-logs: ## Exibe os logs dos containers
	$(ENGINE) -f $(COMPOSE_FILE_PATH) logs -f --tail=200
