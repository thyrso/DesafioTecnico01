.PHONY: help build run test test-coverage docker-build docker-up docker-down docker-logs clean

help: ## Mostra esta mensagem de ajuda
	@echo "Comandos disponíveis:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Compila a aplicação
	go build -o server ./cmd/server

run: ## Executa a aplicação localmente
	go run cmd/server/main.go

test: ## Executa os testes unitários
	go test -v ./...

test-coverage: ## Executa os testes com cobertura
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Cobertura gerada em coverage.html"

docker-build: ## Faz build das imagens Docker
	docker-compose build

docker-up: ## Inicia os containers
	docker-compose up -d
	@echo "Aplicação iniciada em http://localhost:8080"
	@echo "Redis disponível em localhost:6379"

docker-down: ## Para os containers
	docker-compose down

docker-logs: ## Mostra os logs dos containers
	docker-compose logs -f

docker-restart: docker-down docker-up ## Reinicia os containers

clean: ## Remove arquivos gerados
	rm -f server coverage.out coverage.html
	go clean

deps: ## Baixa as dependências
	go mod download
	go mod tidy

integration-test: ## Executa testes de integração (requer aplicação rodando)
	@bash tests/integration_test.sh

redis-cli: ## Conecta ao Redis CLI
	docker-compose exec redis redis-cli

redis-flush: ## Limpa todos os dados do Redis
	docker-compose exec redis redis-cli FLUSHALL
	@echo "Redis limpo com sucesso!"
