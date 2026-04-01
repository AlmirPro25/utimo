$ErrorActionPreference = "Stop"

function Import-DotEnv($path) {
    if (-not (Test-Path $path)) { return }
    Get-Content $path | ForEach-Object {
        $line = $_.Trim()
        if ($line -eq "" -or $line.StartsWith("#")) { return }
        $eq = $line.IndexOf("=")
        if ($eq -lt 1) { return }
        $key = $line.Substring(0, $eq).Trim()
        $value = $line.Substring($eq + 1)
        [Environment]::SetEnvironmentVariable($key, $value, "Process")
    }
}

function New-BasicAuthHeaders() {
    if (-not $env:DASHBOARD_USER -or -not $env:DASHBOARD_PASS) {
        return @{}
    }
    $bytes = [System.Text.Encoding]::UTF8.GetBytes("$($env:DASHBOARD_USER):$($env:DASHBOARD_PASS)")
    $token = [Convert]::ToBase64String($bytes)
    return @{ Authorization = "Basic $token" }
}

function Test-Endpoint($name, $url, $headers = @{}) {
    try {
        $res = Invoke-WebRequest -Uri $url -TimeoutSec 8 -UseBasicParsing -Headers $headers
        if ($res.StatusCode -ge 200 -and $res.StatusCode -lt 300) {
            Write-Host "[ok] $name -> $($res.StatusCode) ($url)" -ForegroundColor Green
            return $true
        }
        Write-Host "[fail] $name -> $($res.StatusCode) ($url)" -ForegroundColor Red
        return $false
    } catch {
        Write-Host "[fail] $name -> $url ($($_.Exception.Message))" -ForegroundColor Red
        return $false
    }
}

$root = Resolve-Path (Join-Path $PSScriptRoot "..")
Import-DotEnv (Join-Path $root ".env.production")
$authHeaders = New-BasicAuthHeaders

$allOk = $true
$allOk = (Test-Endpoint "frontend" "http://localhost:3000") -and $allOk
$allOk = (Test-Endpoint "backend-health" "http://localhost:8080/healthz") -and $allOk
$allOk = (Test-Endpoint "backend-system" "http://localhost:8080/api/v1/system/status" $authHeaders) -and $allOk
$allOk = (Test-Endpoint "adapter-health" "http://localhost:3001/healthz") -and $allOk
$allOk = (Test-Endpoint "adapter-session" "http://localhost:8080/api/v1/system/adapter/session" $authHeaders) -and $allOk

if ($allOk) {
    Write-Host ""
    Write-Host "Healthcheck finalizado: AMBIENTE OK" -ForegroundColor Green
    exit 0
}

Write-Host ""
Write-Host "Healthcheck finalizado: HA FALHAS (ver logs em .\\logs\\)" -ForegroundColor Red
exit 1
