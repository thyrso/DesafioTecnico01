# Setup Script - Windows PowerShell
# Este script verifica e prepara o ambiente

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  Rate Limiter - Setup e Verificação" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Verificar Docker
Write-Host "Verificando Docker..." -ForegroundColor Yellow
try {
    $dockerVersion = docker --version
    Write-Host "✓ Docker encontrado: $dockerVersion" -ForegroundColor Green
} catch {
    Write-Host "✗ Docker não encontrado. Por favor, instale o Docker Desktop." -ForegroundColor Red
    exit 1
}

# Verificar Docker Compose
Write-Host "Verificando Docker Compose..." -ForegroundColor Yellow
try {
    $composeVersion = docker-compose --version
    Write-Host "✓ Docker Compose encontrado: $composeVersion" -ForegroundColor Green
} catch {
    Write-Host "✗ Docker Compose não encontrado." -ForegroundColor Red
    exit 1
}

Write-Host ""

# Verificar Go (opcional)
Write-Host "Verificando Go (opcional)..." -ForegroundColor Yellow
try {
    $goVersion = go version
    Write-Host "✓ Go encontrado: $goVersion" -ForegroundColor Green
} catch {
    Write-Host "⚠ Go não encontrado (opcional - Docker é suficiente)" -ForegroundColor DarkYellow
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  Iniciando aplicação..." -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Parar containers antigos se existirem
Write-Host "Parando containers antigos..." -ForegroundColor Yellow
docker-compose down 2>$null

# Iniciar containers
Write-Host "Iniciando containers..." -ForegroundColor Yellow
docker-compose up -d

if ($LASTEXITCODE -eq 0) {
    Write-Host "✓ Containers iniciados com sucesso!" -ForegroundColor Green
} else {
    Write-Host "✗ Erro ao iniciar containers" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "Aguardando serviços ficarem prontos..." -ForegroundColor Yellow
Start-Sleep -Seconds 5

# Verificar se a aplicação está respondendo
Write-Host ""
Write-Host "Testando aplicação..." -ForegroundColor Yellow

$maxRetries = 10
$retryCount = 0
$success = $false

while ($retryCount -lt $maxRetries -and -not $success) {
    try {
        $response = Invoke-WebRequest -Uri "http://localhost:8080/health" -UseBasicParsing -TimeoutSec 2
        if ($response.StatusCode -eq 200) {
            $success = $true
            Write-Host "✓ Aplicação está respondendo!" -ForegroundColor Green
            Write-Host ""
            Write-Host "Response: $($response.Content)" -ForegroundColor Gray
        }
    } catch {
        $retryCount++
        Write-Host "  Tentativa $retryCount/$maxRetries..." -ForegroundColor Gray
        Start-Sleep -Seconds 2
    }
}

if (-not $success) {
    Write-Host "✗ Aplicação não está respondendo" -ForegroundColor Red
    Write-Host ""
    Write-Host "Logs da aplicação:" -ForegroundColor Yellow
    docker-compose logs app
    exit 1
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  Setup Completo!" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

Write-Host "Aplicação está rodando em: http://localhost:8080" -ForegroundColor Green
Write-Host "Redis está disponível em: localhost:6379" -ForegroundColor Green
Write-Host ""

Write-Host "Próximos passos:" -ForegroundColor Yellow
Write-Host "  1. Ver logs:        docker-compose logs -f app" -ForegroundColor White
Write-Host "  2. Executar testes: .\test-ratelimiter.ps1" -ForegroundColor White
Write-Host "  3. Parar serviços:  docker-compose down" -ForegroundColor White
Write-Host ""

Write-Host "Documentação:" -ForegroundColor Yellow
Write-Host "  - QUICKSTART.md - Guia rápido" -ForegroundColor White
Write-Host "  - README.md     - Documentação completa" -ForegroundColor White
Write-Host "  - EXAMPLES.md   - Exemplos de uso" -ForegroundColor White
Write-Host ""

# Perguntar se quer executar os testes
Write-Host "Deseja executar os testes de integração agora? (S/N)" -ForegroundColor Cyan
$response = Read-Host

if ($response -eq "S" -or $response -eq "s") {
    Write-Host ""
    Write-Host "Executando testes..." -ForegroundColor Yellow
    Write-Host ""
    .\test-ratelimiter.ps1
}

Write-Host ""
Write-Host "Pronto para uso! 🎉" -ForegroundColor Green
Write-Host ""
