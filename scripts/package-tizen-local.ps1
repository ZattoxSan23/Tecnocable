param()

$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..')).Path.TrimEnd('\')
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

if (-not (Test-Path -LiteralPath 'T:\tizen\dist\config.xml')) {
    throw 'Falta tizen/dist. Ejecuta npm --prefix tizen run build.'
}
$sdkInfo = 'T:\.tools\tizen-sdk\sdk.info'
if (-not (Test-Path -LiteralPath $sdkInfo)) { throw 'No se encontró Tizen Studio.' }
$original = Get-Content -LiteralPath $sdkInfo -Raw
try {
    @(
        'TIZEN_SDK_INSTALLED_PATH=T:\.tools\tizen-sdk',
        'TIZEN_SDK_DATA_PATH=T:\.tools\tizen-data',
        'JDK_PATH=T:\.tools\tizen-sdk\jdk'
    ) | Set-Content -LiteralPath $sdkInfo -Encoding ASCII
    Push-Location $repo
    try {
        cmd /d /c 'cd /d T:\ & set JAVA_TOOL_OPTIONS=-Duser.home=T:\.tools\tizen-data & T:\.tools\tizen-sdk\tools\ide\bin\tizen.bat package -t wgt -s Tecnocable -- T:\tizen\dist'
        if ($LASTEXITCODE -ne 0) { throw "Falló la firma Tizen (código $LASTEXITCODE)." }
    } finally { Pop-Location }
} finally {
    Set-Content -LiteralPath $sdkInfo -Value $original -Encoding ASCII
}
if (-not (Test-Path -LiteralPath 'T:\tizen\dist\Tecnocable GO.wgt')) {
    throw 'La CLI terminó sin generar el WGT.'
}
Write-Output 'WGT firmado: tizen/dist/Tecnocable GO.wgt'
