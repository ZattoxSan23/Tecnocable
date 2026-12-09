$ErrorActionPreference = 'Stop'

$agency = Split-Path -Parent $MyInvocation.MyCommand.Path
$root = Split-Path -Parent $agency
$bridgeScript = Join-Path $agency 'server\live.py'

$python = Get-ChildItem (Join-Path $root 'tools\hermes\data\tools') -Recurse -Filter python.exe -ErrorAction SilentlyContinue |
  Select-Object -First 1 -ExpandProperty FullName

if (-not $python) {
  throw 'No encontré el Python incluido en tools/hermes/data/tools.'
}

if (-not (Test-Path (Join-Path $agency 'node_modules'))) {
  Write-Host '[live] instalando dependencias del front-end...'
  Push-Location $agency
  try { npm install } finally { Pop-Location }
}

Write-Host '[live] arrancando bridge local en http://127.0.0.1:8790 ...'
$bridge = Start-Process -FilePath $python -ArgumentList "`"$bridgeScript`"" -PassThru -NoNewWindow

$ready = $false
for ($i = 0; $i -lt 30; $i++) {
  try {
    $response = Invoke-WebRequest -UseBasicParsing -Uri 'http://127.0.0.1:8790/api/health' -TimeoutSec 1
    if ($response.StatusCode -eq 200) { $ready = $true; break }
  } catch {
    Start-Sleep -Milliseconds 300
  }
}

if (-not $ready) {
  Write-Warning '[live] el bridge no respondió; la web igual arrancará en modo estático.'
} else {
  Write-Host "[live] bridge listo (pid $($bridge.Id))"
}

Push-Location $agency
try {
  npm run dev -- --host 127.0.0.1
} finally {
  Pop-Location
  if ($bridge -and -not $bridge.HasExited) {
    Write-Host '[live] deteniendo bridge...'
    Stop-Process -Id $bridge.Id -Force -ErrorAction SilentlyContinue
  }
}
