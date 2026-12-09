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

$package = 'T:\tizen\dist\Tecnocable GO.wgt'
$exe = 'T:\.tools\tizen-tv-10\data\tools\sec-tv-simulator\simulator.exe'
if (-not (Test-Path -LiteralPath $package)) { throw 'Falta el WGT firmado en tizen/dist.' }
if (-not (Test-Path -LiteralPath $exe)) { throw 'No se encontró el simulador Samsung.' }

$title = 'Samsung Tizen TV Web Simulator'
$existing = Get-TVVisibleWindow $title
if (-not $existing) {
    $hidden = Get-Process -Name simulator -ErrorAction SilentlyContinue |
        Where-Object { $_.MainWindowTitle -eq $title -and $_.Path -like 'T:\.tools\*' }
    $hidden | ForEach-Object { Stop-Process -Id $_.Id -Force }
    New-Item -ItemType Directory -Path 'T:\.tools\tizen-websim-profile' -Force | Out-Null
    $arguments = '"T:\tizen\dist" --user-data-dir=T:\.tools\tizen-websim-profile' +
        ' --disable-crash-reporter --in-process-gpu --use-angle=d3d11' +
        ' --disable-features=Vulkan --remote-debugging-port=9222'
    $processId = Start-TVVisibleProcess $exe $arguments (Split-Path $exe)
    $existing = [pscustomobject]@{ ProcessId = $processId }
}

Add-Type -AssemblyName System.Windows.Forms
$screen = [System.Windows.Forms.Screen]::AllScreens | Sort-Object { $_.Bounds.X } | Select-Object -First 1
$x = $screen.Bounds.Right - 760
$y = $screen.Bounds.Y + 80

$page = $null
for ($attempt = 0; $attempt -lt 25; $attempt++) {
    Start-Sleep -Seconds 1
    try {
        $pages = Invoke-RestMethod 'http://127.0.0.1:9222/json' -TimeoutSec 2
        $page = @($pages) | Where-Object { $_.type -eq 'page' -and $_.url -like '*ripple.html*' } |
            Select-Object -First 1
        if ($page) { break }
    } catch { }
}
if (-not $page) { throw 'Samsung abrió sin acceso al control local de DevTools (puerto 9222).' }

$socket = [Net.WebSockets.ClientWebSocket]::new()
$socket.ConnectAsync([uri]$page.webSocketDebuggerUrl, [Threading.CancellationToken]::None).GetAwaiter().GetResult() | Out-Null
function Invoke-Cdp([int]$id, [string]$method, [hashtable]$parameters) {
    $payload = @{ id = $id; method = $method; params = $parameters } | ConvertTo-Json -Depth 8 -Compress
    $bytes = [Text.Encoding]::UTF8.GetBytes($payload)
    $socket.SendAsync([ArraySegment[byte]]::new($bytes), [Net.WebSockets.WebSocketMessageType]::Text,
        $true, [Threading.CancellationToken]::None).GetAwaiter().GetResult() | Out-Null
    $buffer = New-Object byte[] 65536
    $timeout = [Threading.CancellationTokenSource]::new(15000)
    try {
        while ($true) {
            $received = $socket.ReceiveAsync([ArraySegment[byte]]::new($buffer), $timeout.Token).GetAwaiter().GetResult()
            $message = [Text.Encoding]::UTF8.GetString($buffer, 0, $received.Count)
            try { $response = $message | ConvertFrom-Json } catch { continue }
            if ($response.id -eq $id) {
                if ($response.error) { throw ($response.error | ConvertTo-Json -Compress) }
                if ($response.result.exceptionDetails) {
                    throw "$method ($id): $($response.result.exceptionDetails.exception.description)"
                }
                return $response
            }
        }
    } finally { $timeout.Dispose() }
}
function Invoke-CdpExpression([int]$id, [string]$expression, [bool]$byValue = $true, [bool]$awaitPromise = $false) {
    $reply = Invoke-Cdp $id 'Runtime.evaluate' @{
        expression = $expression; returnByValue = $byValue; awaitPromise = $awaitPromise
    }
    return $reply.result.result
}

try {
    $inputObject = Invoke-CdpExpression 101 "document.getElementById('options-file-wgt-select')" $false
    if (-not $inputObject.objectId) { throw 'No se encontró la entrada WGT del simulador.' }
    Invoke-Cdp 102 'DOM.setFileInputFiles' @{ files = @($package); objectId = $inputObject.objectId } | Out-Null
    Invoke-CdpExpression 103 "document.getElementById('options-file-wgt-select').dispatchEvent(new Event('change',{bubbles:true}))" | Out-Null
    $ready = $false
    for ($attempt = 0; $attempt -lt 15; $attempt++) {
        Start-Sleep -Seconds 1
        $info = Invoke-CdpExpression 104 'document.getElementById("package-list-box").innerText'
        if ($info.value -like '*TCGO000001*') { $ready = $true; break }
    }
    if (-not $ready) { throw 'El simulador no reconoció el WGT.' }
    Invoke-CdpExpression 105 'document.getElementById("package-install-btn").click()' | Out-Null
    Start-Sleep -Seconds 2
    $apps = Invoke-CdpExpression 106 'new Promise(r=>document.querySelector("iframe").contentWindow.tizen.appList.getAppList(r)).then(x=>JSON.stringify(x))' $true $true
    if ($apps.value -notlike '*Tecnocable GO*') { throw 'No se instaló Tecnocable GO.' }
    $currentScreen = Invoke-CdpExpression 111 'document.querySelector("iframe").contentDocument.body.innerText.slice(0,1000)'
    if ($currentScreen.value -match 'Inicia sesión|Quién está viendo|USAR DNI|TECNOCABLE') {
        Show-TVVisibleWindow $title $x $y 740 620 | Out-Null
        Write-Output "Samsung TV Web Simulator visible con Tecnocable GO (PID $($existing.ProcessId))."
        return
    }
    Invoke-CdpExpression 107 '(()=>{const frame=document.querySelector("iframe"); frame.src=frame.contentWindow.tizen.appList.getAppLauncherUrl(); return frame.src})()' | Out-Null
    $itemReady = $false
    for ($attempt = 0; $attempt -lt 12; $attempt++) {
        Start-Sleep -Seconds 1
        $state = Invoke-CdpExpression 110 'JSON.stringify({item:!!document.querySelector("iframe").contentDocument.getElementById("app_launcher_gridlist_item_0"),text:document.querySelector("iframe").contentDocument.body.innerText.slice(0,300)})'
        $status = $state.value | ConvertFrom-Json
        if ($status.text -match 'Inicia sesi|Quién está viendo|USAR DNI|TECNOCABLE') {
            Show-TVVisibleWindow $title $x $y 740 620 | Out-Null
            Write-Output "Samsung TV Web Simulator visible con Tecnocable GO (PID $($existing.ProcessId))."
            return
        }
        if ($status.item) { $itemReady = $true; break }
    }
    if (-not $itemReady) { throw 'El lanzador de Samsung no mostró Tecnocable GO.' }
    Invoke-CdpExpression 108 '(()=>{const frame=document.querySelector("iframe"); const item=frame.contentDocument.getElementById("app_launcher_gridlist_item_0"); if(!item) throw Error("No aparece Tecnocable GO"); item.focus(); frame.contentWindow.handelKeyEvent({keyCode:frame.contentWindow.TvKeyCode.KEY_ENTER}); return "opened"})()' | Out-Null
    Start-Sleep -Seconds 2
    $screen = Invoke-CdpExpression 109 'document.querySelector("iframe").contentDocument.body.innerText.slice(0,1000)'
    if ($screen.value -notmatch 'Inicia sesión|Quién está viendo|USAR DNI|TECNOCABLE') {
        throw 'La app se abrió, pero no se reconoció la pantalla inicial.'
    }
    Show-TVVisibleWindow $title $x $y 740 620 | Out-Null
    Write-Output "Samsung TV Web Simulator visible con Tecnocable GO (PID $($existing.ProcessId))."
} finally {
    $socket.Dispose()
}
