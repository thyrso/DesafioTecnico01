# Script de testes para Windows PowerShell
# Execute: .\test-ratelimiter.ps1

$BaseUrl = "http://localhost:8080"

Write-Host ""
Write-Host "==================================" -ForegroundColor Cyan
Write-Host "Rate Limiter - Testes de Integracao" -ForegroundColor Cyan
Write-Host "==================================" -ForegroundColor Cyan
Write-Host ""

# Funcao auxiliar para fazer requisicao
function Invoke-TestRequest {
    param(
        [string]$Url,
        [hashtable]$Headers = @{}
    )
    
    try {
        $response = Invoke-WebRequest -Uri $Url -Headers $Headers -Method GET -UseBasicParsing -ErrorAction Stop
        return @{
            Success = $true
            StatusCode = $response.StatusCode
            Body = $response.Content
        }
    } catch {
        $statusCode = 0
        $body = ""
        
        if ($_.Exception.Response) {
            $statusCode = [int]$_.Exception.Response.StatusCode
            $stream = $_.Exception.Response.GetResponseStream()
            $reader = New-Object System.IO.StreamReader($stream)
            $body = $reader.ReadToEnd()
            $reader.Close()
            $stream.Close()
        }
        
        return @{
            Success = $false
            StatusCode = $statusCode
            Body = $body
        }
    }
}

# Teste 1: Health check
Write-Host "Teste 1: Health Check" -ForegroundColor Yellow
$result = Invoke-TestRequest -Url "$BaseUrl/health"

if ($result.Success -and $result.Body -match "ok") {
    Write-Host "[OK] Health check passou" -ForegroundColor Green
} else {
    Write-Host "[ERRO] Health check falhou (HTTP $($result.StatusCode))" -ForegroundColor Red
}
Write-Host ""

# Teste 2: IP Rate Limiting - Dentro do limite
Write-Host "Teste 2: IP Rate Limiting - Dentro do Limite (5 requisicoes)" -ForegroundColor Yellow
$successCount = 0

for ($i = 1; $i -le 5; $i++) {
    $result = Invoke-TestRequest -Url "$BaseUrl/api/hello"
    if ($result.Success) {
        $successCount++
    }
    Start-Sleep -Milliseconds 100
}

if ($successCount -eq 5) {
    Write-Host "[OK] Todas as 5 requisicoes foram bem-sucedidas" -ForegroundColor Green
} else {
    Write-Host "[ERRO] Esperava 5 requisicoes bem-sucedidas, obteve $successCount" -ForegroundColor Red
}
Write-Host ""

# Teste 3: IP Rate Limiting - Exceder limite
Write-Host "Teste 3: IP Rate Limiting - Exceder Limite (6a requisicao)" -ForegroundColor Yellow
Start-Sleep -Seconds 1  # Aguardar reset da janela

# Fazer 5 requisicoes rapidamente
for ($i = 1; $i -le 5; $i++) {
    Invoke-TestRequest -Url "$BaseUrl/api/hello" | Out-Null
}

# 6a requisicao deve ser bloqueada
$result = Invoke-TestRequest -Url "$BaseUrl/api/hello"

if ($result.StatusCode -eq 429) {
    Write-Host "[OK] 6a requisicao bloqueada com HTTP 429" -ForegroundColor Green
    if ($result.Body -match "maximum number of requests") {
        Write-Host "[OK] Mensagem de erro correta" -ForegroundColor Green
    } else {
        Write-Host "[ERRO] Mensagem de erro incorreta" -ForegroundColor Red
    }
} else {
    Write-Host "[ERRO] Esperava HTTP 429, obteve HTTP $($result.StatusCode)" -ForegroundColor Red
}
Write-Host ""

# Aguardar para proximo teste
Write-Host "Aguardando 5 segundos para reset do rate limit..." -ForegroundColor Gray
Start-Sleep -Seconds 5
Write-Host ""

# Teste 4: Token Rate Limiting - Dentro do limite
Write-Host "Teste 4: Token Rate Limiting - Dentro do Limite (100 req/s para abc123)" -ForegroundColor Yellow
$successCount = 0
$headers = @{ "API_KEY" = "abc123" }

for ($i = 1; $i -le 10; $i++) {
    $result = Invoke-TestRequest -Url "$BaseUrl/api/data" -Headers $headers
    if ($result.Success) {
        $successCount++
    }
    Start-Sleep -Milliseconds 50
}

if ($successCount -eq 10) {
    Write-Host "[OK] Todas as 10 requisicoes com token foram bem-sucedidas" -ForegroundColor Green
} else {
    Write-Host "[ERRO] Esperava 10 requisicoes bem-sucedidas, obteve $successCount" -ForegroundColor Red
}
Write-Host ""

# Teste 5: Prioridade de Token sobre IP
Write-Host "Teste 5: Token Rate Limit tem prioridade sobre IP limit" -ForegroundColor Yellow
Start-Sleep -Seconds 1

# Primeiro, exceder limite por IP sem token
for ($i = 1; $i -le 6; $i++) {
    Invoke-TestRequest -Url "$BaseUrl/api/hello" | Out-Null
}

# Agora tentar com token (deve funcionar porque token tem limite maior)
$result = Invoke-TestRequest -Url "$BaseUrl/api/hello" -Headers $headers

if ($result.Success) {
    Write-Host "[OK] Requisicao com token foi bem-sucedida apesar do IP estar limitado" -ForegroundColor Green
} else {
    Write-Host "[ERRO] Esperava HTTP 200, obteve HTTP $($result.StatusCode)" -ForegroundColor Red
}
Write-Host ""

Write-Host "==================================" -ForegroundColor Cyan
Write-Host "Testes concluidos!" -ForegroundColor Cyan
Write-Host "==================================" -ForegroundColor Cyan
Write-Host ""
