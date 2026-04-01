$ErrorActionPreference = "Stop"

function Write-Step($msg) {
    Write-Host "[stop] $msg" -ForegroundColor Yellow
}

$root = Resolve-Path (Join-Path $PSScriptRoot "..")
$pidFile = Join-Path $root ".runtime\local-prod-pids.json"

if (-not (Test-Path $pidFile)) {
    Write-Step "Nenhum PID file encontrado. Nada para parar."
    exit 0
}

$data = Get-Content $pidFile | ConvertFrom-Json
$pids = @($data.backendPid, $data.adapterPid, $data.frontendPid) | Where-Object { $_ }

foreach ($procId in $pids) {
    try {
        Stop-Process -Id $procId -Force -ErrorAction Stop
        Write-Step "Processo encerrado: PID $procId"
    } catch {
        Write-Step "PID $procId ja estava parado."
    }
}

Remove-Item -Path $pidFile -Force -ErrorAction SilentlyContinue
Write-Step "Ambiente local encerrado."
