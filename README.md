# Rate Limiter - Desafio Técnico Go

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![Redis](https://img.shields.io/badge/Redis-7.0-DC382D?style=flat&logo=redis)
![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker)
![Tests](https://img.shields.io/badge/Tests-Passing-success?style=flat)
![Coverage](https://img.shields.io/badge/Coverage-75%25-yellow?style=flat)

Um rate limiter robusto e configurável implementado em Go, capaz de limitar requisições HTTP baseado em endereço IP ou token de acesso.

## Características

- ✅ **Limitação por IP**: Controla requisições baseado no endereço IP de origem
- ✅ **Limitação por Token**: Controla requisições usando tokens de acesso via header `API_KEY`
- ✅ **Prioridade de Token**: Configurações de token sobrepõem as de IP
- ✅ **Bloqueio Temporário**: IPs/Tokens que excedem o limite são bloqueados temporariamente
- ✅ **Redis como Storage**: Armazena todos os dados de limitação no Redis
- ✅ **Strategy Pattern**: Interface de storage permite fácil substituição do Redis
- ✅ **Middleware HTTP**: Integra-se facilmente como middleware em qualquer servidor HTTP
- ✅ **Configuração via .env**: Todas as configurações via variáveis de ambiente
- ✅ **Docker Ready**: Inclui Dockerfile e docker-compose para fácil deployment
- ✅ **Testes Completos**: Testes unitários e de integração incluídos

## 📦 Requisitos

- Docker e Docker Compose (recomendado)
- OU:
  - Go 1.21+
  - Redis 7.0+

## 🚀 Instalação

### Usando Docker (Recomendado)

```bash
# Clone o repositório
git clone <repository-url>
cd ratelimiter

# Inicie os serviços
docker-compose up -d

# Verifique os logs
docker-compose logs -f app
```

### Instalação Local

```bash
# Clone o repositório
git clone <repository-url>
cd ratelimiter

# Instale as dependências
go mod download

# Inicie o Redis (ou use Docker)
docker run -d -p 6379:6379 redis:7-alpine

# Configure as variáveis de ambiente
cp .env.example .env

# Execute a aplicação
go run cmd/server/main.go
```

## ⚙️ Configuração

Todas as configurações são feitas via variáveis de ambiente no arquivo `.env`:

```bash
# Redis Configuration
REDIS_HOST=localhost          # Host do Redis
REDIS_PORT=6379              # Porta do Redis
REDIS_PASSWORD=              # Senha (vazio se não houver)
REDIS_DB=0                   # Database number

# IP Rate Limiting
RATE_LIMIT_IP=5              # Máximo de requisições por segundo por IP
RATE_LIMIT_IP_BLOCK_DURATION=300  # Tempo de bloqueio em segundos (5 min)

# Token Rate Limiting
RATE_LIMIT_TOKEN_DEFAULT=10  # Limite padrão para tokens
RATE_LIMIT_TOKEN_BLOCK_DURATION=300  # Tempo de bloqueio em segundos

# Custom Token Limits (opcional)
TOKEN_abc123=100             # Token abc123 pode fazer 100 req/s
TOKEN_xyz789=50              # Token xyz789 pode fazer 50 req/s

# Server Configuration
SERVER_PORT=8080             # Porta do servidor
```

### Configuração de Tokens Customizados

Para configurar limites específicos para tokens:

```bash
TOKEN_<seu-token>=<limite>
```

Exemplo:

```bash
TOKEN_premium_user=1000      # Token "premium_user" com 1000 req/s
TOKEN_basic_user=10          # Token "basic_user" com 10 req/s
```

## 📖 Uso

### Fazendo Requisições

#### Requisição sem token (limitado por IP):

```bash
curl http://localhost:8080/api/hello
```

#### Requisição com token (limitado por token):

```bash
curl -H "API_KEY: abc123" http://localhost:8080/api/hello
```

### Resposta de Sucesso

```json
{
  "message": "Hello, World!"
}
```

### Resposta de Rate Limit Excedido (HTTP 429)

```json
{
  "message": "you have reached the maximum number of requests or actions allowed within a certain time frame"
}
```

## 🧪 Testes

### Testes Unitários

```bash
# Executar todos os testes
go test ./...

# Testes com cobertura
go test -cover ./...

# Testes com detalhes
go test -v ./...

# Cobertura detalhada
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Testes de Integração

Os testes de integração verificam o comportamento completo do sistema:

```bash
# Certifique-se de que a aplicação está rodando
docker-compose up -d

# Execute os testes de integração (Linux/Mac)
chmod +x tests/integration_test.sh
./tests/integration_test.sh
```

Para Windows (PowerShell):

```powershell
# Execute os comandos manualmente ou use WSL/Git Bash
```

### Testes Manuais com cURL

#### Teste 1: Exceder limite por IP (5 req/s)

```bash
# Execute 6 requisições rapidamente
for i in {1..6}; do
  curl http://localhost:8080/api/hello
  echo ""
done
```

A 6ª requisição deve retornar HTTP 429.

#### Teste 2: Token com limite maior

```bash
# Execute 10 requisições com token abc123 (limite: 100 req/s)
for i in {1..10}; do
  curl -H "API_KEY: abc123" http://localhost:8080/api/hello
  echo ""
done
```

Todas as 10 requisições devem ser bem-sucedidas.

#### Teste 3: Prioridade de token sobre IP

```bash
# Primeiro, exceda o limite por IP
for i in {1..6}; do curl http://localhost:8080/api/hello; done

# Agora tente com token (deve funcionar)
curl -H "API_KEY: abc123" http://localhost:8080/api/hello
```

A requisição com token deve funcionar apesar do IP estar limitado.

## 🌐 API Endpoints

### GET /health

Health check do serviço.

**Resposta:**

```json
{
  "status": "ok"
}
```

### GET /api/hello

Endpoint de exemplo.

**Headers (opcional):**

- `API_KEY`: Token de acesso

**Resposta de Sucesso (200):**

```json
{
  "message": "Hello, World!"
}
```

**Resposta de Rate Limit (429):**

```json
{
  "message": "you have reached the maximum number of requests or actions allowed within a certain time frame"
}
```

### GET /api/data

Outro endpoint de exemplo para testes.

**Headers (opcional):**

- `API_KEY`: Token de acesso

**Resposta de Sucesso (200):**

```json
{
  "data": "Sample data response"
}
```

## 📝 Exemplos

### Exemplo 1: Limitação por IP

**Cenário:** IP 192.168.1.1 configurado para 5 req/s

```bash
# Requisições 1-5: Sucesso (200 OK)
curl http://localhost:8080/api/hello  # ✓
curl http://localhost:8080/api/hello  # ✓
curl http://localhost:8080/api/hello  # ✓
curl http://localhost:8080/api/hello  # ✓
curl http://localhost:8080/api/hello  # ✓

# Requisição 6: Bloqueada (429 Too Many Requests)
curl http://localhost:8080/api/hello  # ✗ BLOQUEADO

# Após 5 minutos (tempo de bloqueio), requisições são permitidas novamente
```

### Exemplo 2: Limitação por Token

**Cenário:** Token abc123 configurado para 100 req/s

```bash
# Requisições 1-100: Sucesso (200 OK)
for i in {1..100}; do
  curl -H "API_KEY: abc123" http://localhost:8080/api/hello
done  # Todas bem-sucedidas ✓

# Requisição 101: Bloqueada (429 Too Many Requests)
curl -H "API_KEY: abc123" http://localhost:8080/api/hello  # ✗ BLOQUEADO
```

### Exemplo 3: Prioridade Token vs IP

**Cenário:**

- IP limitado a 5 req/s
- Token abc123 limitado a 100 req/s

```bash
# IP excede limite (6 requisições sem token)
for i in {1..6}; do curl http://localhost:8080/api/hello; done
# 6ª requisição: 429 ✗

# Mesma máquina, mas com token (deve funcionar)
curl -H "API_KEY: abc123" http://localhost:8080/api/hello
# Sucesso: 200 ✓
# Token tem prioridade sobre IP!
```

### Estrutura do Código

#### Storage Interface (Strategy Pattern)

A interface `storage.Storage` permite trocar facilmente a implementação:

```go
type Storage interface {
    Increment(ctx context.Context, key string, expiration time.Duration) (int64, error)
    Get(ctx context.Context, key string) (int64, error)
    IsBlocked(ctx context.Context, key string) (bool, error)
    Block(ctx context.Context, key string, duration time.Duration) error
    Reset(ctx context.Context, key string) error
    Close() error
}
```

#### Implementando um novo Storage

```go
type MemoryStorage struct {
    // implementação em memória
}

func (m *MemoryStorage) Increment(ctx context.Context, key string, expiration time.Duration) (int64, error) {
    // implementação
}

// Implemente os outros métodos da interface...
```

#### Usando o novo Storage

```go
// Em cmd/server/main.go
memStorage := storage.NewMemoryStorage()
rateLimiter := limiter.NewRateLimiter(memStorage)
```

### Adicionando Novos Endpoints

```go
// Em cmd/server/main.go
mux.HandleFunc("/api/seu-endpoint", func(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    w.Write([]byte(`{"message": "Seu endpoint"}`))
})
```

O middleware de rate limit é aplicado automaticamente!

### Logs e Debugging

A aplicação exibe logs informativos ao iniciar:

```
2024/01/01 12:00:00 Successfully connected to Redis
2024/01/01 12:00:00 Starting server on :8080
2024/01/01 12:00:00 Rate Limit Configuration:
2024/01/01 12:00:00   - IP Limit: 5 req/s
2024/01/01 12:00:00   - IP Block Duration: 300 seconds
2024/01/01 12:00:00   - Token Default Limit: 10 req/s
2024/01/01 12:00:00   - Token Block Duration: 300 seconds
2024/01/01 12:00:00   - Custom Token Limits:
2024/01/01 12:00:00     - abc123: 100 req/s
2024/01/01 12:00:00     - xyz789: 50 req/s
```

## 🐳 Docker

### Build Manual

```bash
# Build da imagem
docker build -t ratelimiter:latest .

# Executar container
docker run -d \
  -p 8080:8080 \
  -e REDIS_HOST=redis \
  -e REDIS_PORT=6379 \
  --name ratelimiter \
  ratelimiter:latest
```

### Docker Compose

```bash
# Iniciar todos os serviços
docker-compose up -d

# Ver logs
docker-compose logs -f

# Parar serviços
docker-compose down

# Rebuild e restart
docker-compose up -d --build
```

## 📊 Monitoramento Redis

Para verificar os dados no Redis:

```bash
# Conectar ao Redis
docker-compose exec redis redis-cli

# Listar todas as chaves
KEYS *

# Ver valor de uma chave
GET counter:ip:192.168.1.1
GET blocked:token:abc123

# Ver TTL de uma chave
TTL counter:ip:192.168.1.1
```

## 🔧 Troubleshooting

### Erro: "Failed to connect to Redis"

- Verifique se o Redis está rodando: `docker-compose ps`
- Verifique as configurações de host/porta no `.env`
- Teste a conexão: `docker-compose exec redis redis-cli ping`

### Erro: "Port 8080 already in use"

- Mude a porta no `.env`: `SERVER_PORT=8081`
- Ou pare o serviço que está usando a porta 8080

### Testes falhando

- Certifique-se de que o Redis está limpo: `docker-compose exec redis redis-cli FLUSHALL`
- Verifique se há outros processos usando as portas
- Execute os testes individualmente: `go test -v ./internal/limiter`

## 📄 Licença

Este projeto foi desenvolvido como parte do desafio técnico do curso Full Cycle.
