param()

$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path.TrimEnd('\')
. (Join-Path $PSScriptRoot 'tv-desktop.ps1')
$mapping = cmd /d /c subst | Where-Object { $_ -match '^T:\\: => ' } | Select-Object -First 1
if ($mapping) {
    $target = ($mapping -split ' => ', 2)[1].TrimEnd('\')
    if (-not [string]::Equals($target, $repo, [StringComparison]::OrdinalIgnoreCase)) {
        throw "La unidad T: ya apunta a $target"
    }
} else {
    Push-Location $repo
    try { cmd /d /c 'subst T: .' | Out-Null } finally { Pop-Location }
}

$title = 'webOS TV 26 Simulator'
$existing = Get-TVVisibleWindow $title
Add-Type -AssemblyName System.Windows.Forms
$screen = [System.Windows.Forms.Screen]::AllScreens | Sort-Object { $_.Bounds.X } | Select-Object -First 1
$x = $screen.Bounds.X + 20
$y = $screen.Bounds.Y + 60
if ($existing) {
    Show-TVVisibleWindow $title $x $y 1280 760 | Out-Null
    Write-Output "webOS ya está visible (PID $($existing.ProcessId))."
    exit 0
}

$exe = 'T:\.tools\lg-fresh\webOS_TV_26_Simulator_1.5.0\webOS_TV_26_Simulator_1.5.0.exe'
if (-not (Test-Path -LiteralPath $exe)) {
    $exe = 'T:\.tools\WebOS_TV_26_Simulator_1.5.0\webOS_TV_26_Simulator_1.5.0.exe'
}
if (-not (Test-Path -LiteralPath $exe)) { throw 'No se encontró el simulador webOS.' }
if (-not (Test-Path -LiteralPath 'T:\webos\dist\appinfo.json')) { throw 'Falta webos/dist. Ejecuta la compilación del cliente.' }
New-Item -ItemType Directory -Path 'T:\.tools\lg-recovery-profile' -Force | Out-Null
$arguments = '"T:\webos\dist" --in-process-gpu --disable-gpu --disable-gpu-compositing --mute-audio --user-data-dir=T:\.tools\lg-recovery-profile --remote-debugging-port=9223'
$processId = Start-TVVisibleProcess $exe $arguments (Split-Path $exe)
for ($attempt = 0; $attempt -lt 15; $attempt++) {
    Start-Sleep -Seconds 1
    $running = Get-TVVisibleWindow $title
    if ($running -and $running.ProcessId -eq $processId) { break }
}
if (-not $running -or $running.ProcessId -ne $processId) { throw 'webOS no creó una ventana en el escritorio visible.' }
Show-TVVisibleWindow $title $x $y 1280 760 | Out-Null
Write-Output "webOS visible con Tecnocable GO (PID $processId)."
