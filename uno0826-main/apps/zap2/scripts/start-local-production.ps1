param(
    [switch]$SkipInstall,
    [switch]$SkipBuild
)

$ErrorActionPreference = "Stop"

function Write-Step($msg) {
    Write-Host "[start] $msg" -ForegroundColor Cyan
}

function Test-Cmd($name) {
    if (-not (Get-Command $name -ErrorAction SilentlyContinue)) {
        throw "Comando obrigatorio nao encontrado: $name"
    }
}

function Import-DotEnv($path) {
    if (-not (Test-Path $path)) {
        throw "Arquivo de ambiente nao encontrado: $path"
    }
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

function Start-LoggedProcess($name, $workdir, $command, $logFile) {
    $outLog = "$logFile.out.log"
    $errLog = "$logFile.err.log"
    $proc = Start-Process -FilePath "cmd.exe" -ArgumentList "/c", $command -WorkingDirectory $workdir -PassThru -WindowStyle Hidden -RedirectStandardOutput $outLog -RedirectStandardError $errLog
    if (-not $proc -or $proc.Id -le 0) {
        throw "Falha ao iniciar processo: $name"
    }
    Write-Step "$name iniciado (PID $($proc.Id)) | logs: $outLog / $errLog"
    return $proc
}

function Get-PortListeners($port) {
    $raw = netstat -ano | Select-String ":$port\s+.*LISTENING\s+(\d+)$"
    $pids = @()
    foreach ($line in $raw) {
        if ($line.Matches.Count -gt 0) {
            $pids += [int]$line.Matches[0].Groups[1].Value
        }
    }
    return $pids | Select-Object -Unique
}

$root = Resolve-Path (Join-Path $PSScriptRoot "..")
$backendDir = Join-Path $root "backend"
$frontendDir = Join-Path $root "frontend"
$adapterDir = Join-Path $root "whatsapp-adapter"
$runtimeDir = Join-Path $root ".runtime"
$logDir = Join-Path $root "logs"
$envFile = Join-Path $root ".env.production"
$pidFile = Join-Path $runtimeDir "local-prod-pids.json"

if (-not (Test-Path $runtimeDir)) { New-Item -ItemType Directory -Path $runtimeDir | Out-Null }
if (-not (Test-Path $logDir)) { New-Item -ItemType Directory -Path $logDir | Out-Null }

Test-Cmd "node"
Test-Cmd "npm"
Test-Cmd "go"

Write-Step "Carregando variaveis de ambiente"
Import-DotEnv $envFile

$backendPort = if ($env:PORT) { $env:PORT } else { "8080" }
$adapterPort = "3001"
$frontendPort = "3000"

$env:ADAPTER_INTERNAL_URL = if ($env:ADAPTER_INTERNAL_URL) { $env:ADAPTER_INTERNAL_URL } else { "http://localhost:$adapterPort" }
$env:GO_BACKEND_URL = if ($env:GO_BACKEND_URL) { $env:GO_BACKEND_URL } else { "http://localhost:$backendPort" }
$env:FRONTEND_ORIGIN = if ($env:FRONTEND_ORIGIN) { $env:FRONTEND_ORIGIN } else { "http://localhost:$frontendPort" }
$env:REACT_APP_API_URL = if ($env:REACT_APP_API_URL) { $env:REACT_APP_API_URL } else { "http://localhost:$backendPort" }

if (-not $SkipInstall) {
    Write-Step "Instalando dependencias backend/frontend/adapter"
    Push-Location $backendDir
    go mod download | Out-Null
    Pop-Location

    Push-Location $frontendDir
    if (Test-Path (Join-Path $frontendDir "package-lock.json")) {
        npm ci | Out-Null
    } else {
        npm install | Out-Null
    }
    Pop-Location

    Push-Location $adapterDir
    if (Test-Path (Join-Path $adapterDir "package-lock.json")) {
        npm ci | Out-Null
    } else {
        npm install | Out-Null
    }
    Pop-Location
}

if (-not $SkipBuild) {
    Write-Step "Gerando build do frontend"
    Push-Location $frontendDir
    npm run build | Out-Null
    Pop-Location
}

Write-Step "Parando instancia anterior (se existir)"
$knownPids = @()
if (Test-Path $pidFile) {
    try {
        $old = Get-Content $pidFile | ConvertFrom-Json
        foreach ($p in @($old.backendPid, $old.adapterPid, $old.frontendPid)) {
            if ($p) {
                $knownPids += [int]$p
                Stop-Process -Id $p -Force -ErrorAction SilentlyContinue
            }
        }
    } catch {
    }
}

Start-Sleep -Seconds 1

foreach ($port in @($backendPort, $adapterPort, $frontendPort)) {
    $listeners = Get-PortListeners $port
    $foreign = $listeners | Where-Object { $_ -notin $knownPids }
    if ($foreign.Count -gt 0) {
        throw "Porta $port ja esta em uso por PID(s): $($foreign -join ', '). Pare o processo antes de subir o stack local."
    }
}

$backendLog = Join-Path $logDir "backend.log"
$adapterLog = Join-Path $logDir "adapter.log"
$frontendLog = Join-Path $logDir "frontend.log"

Write-Step "Iniciando backend"
$backendCmd = "set PORT=$backendPort&& set ADAPTER_INTERNAL_URL=$env:ADAPTER_INTERNAL_URL&& set DATABASE_URL=$env:DATABASE_URL&& set DASHBOARD_USER=$env:DASHBOARD_USER&& set DASHBOARD_PASS=$env:DASHBOARD_PASS&& set ADAPTER_TOKEN=$env:ADAPTER_TOKEN&& set ALLOWED_ORIGINS=$env:ALLOWED_ORIGINS&& set RATE_LIMIT_REQUESTS=$env:RATE_LIMIT_REQUESTS&& set RATE_LIMIT_WINDOW_SECONDS=$env:RATE_LIMIT_WINDOW_SECONDS&& set ALLOW_SQLITE_FALLBACK=$env:ALLOW_SQLITE_FALLBACK&& set SQLITE_PATH=$env:SQLITE_PATH&& set MEDIA_UPLOAD_DIR=$env:MEDIA_UPLOAD_DIR&& set MEDIA_MAX_SIZE_MB=$env:MEDIA_MAX_SIZE_MB&& set AUTO_REPLY_ENABLED=$env:AUTO_REPLY_ENABLED&& set CODEX_MODEL=$env:CODEX_MODEL&& set CODEX_INSTRUCTIONS=$env:CODEX_INSTRUCTIONS&& go run ./cmd/api"
$backendProc = Start-LoggedProcess "backend" $backendDir $backendCmd $backendLog

Write-Step "Iniciando whatsapp-adapter"
$adapterCmd = "set PORT=$adapterPort&& set GO_BACKEND_URL=$env:GO_BACKEND_URL&& set FRONTEND_ORIGIN=$env:FRONTEND_ORIGIN&& set ADAPTER_TOKEN=$env:ADAPTER_TOKEN&& node index.js"
$adapterProc = Start-LoggedProcess "adapter" $adapterDir $adapterCmd $adapterLog

Write-Step "Publicando frontend build em http://localhost:$frontendPort"
$frontendCmd = "npx --yes serve -s build -l $frontendPort"
$frontendProc = Start-LoggedProcess "frontend" $frontendDir $frontendCmd $frontendLog

$payload = @{
    startedAt   = (Get-Date).ToString("s")
    backendPid  = $backendProc.Id
    adapterPid  = $adapterProc.Id
    frontendPid = $frontendProc.Id
    backendUrl  = "http://localhost:$backendPort"
    adapterUrl  = "http://localhost:$adapterPort"
    frontendUrl = "http://localhost:$frontendPort"
} | ConvertTo-Json

$payload | Out-File -FilePath $pidFile -Encoding utf8

Write-Step "Processos iniciados."
Write-Host "  Frontend: http://localhost:$frontendPort"
Write-Host "  Backend:  http://localhost:$backendPort/healthz"
Write-Host "  Adapter:  http://localhost:$adapterPort/healthz"
Write-Host "Logs em: $logDir"
Write-Host "PIDs em: $pidFile"
Write-Host ""
Write-Host "Proximo passo:"
Write-Host "  powershell -ExecutionPolicy Bypass -File .\scripts\healthcheck-local.ps1"
