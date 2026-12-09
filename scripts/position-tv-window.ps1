param(
    [Parameter(Mandatory)] [string] $Title,
    [Parameter(Mandatory)] [int] $X,
    [Parameter(Mandatory)] [int] $Y,
    [Parameter(Mandatory)] [int] $Width,
    [Parameter(Mandatory)] [int] $Height,
    [Parameter(Mandatory)] [string] $Report
)

$ErrorActionPreference = 'Stop'
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class TVWindowPosition {
    [DllImport("user32.dll")] public static extern bool ShowWindowAsync(IntPtr handle, int command);
    [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr handle);
    [DllImport("user32.dll", SetLastError = true)] public static extern bool SetWindowPos(IntPtr handle, IntPtr after,
        int x, int y, int width, int height, uint flags);
}
'@
try {
    $window = Get-Process | Where-Object { $_.MainWindowTitle -eq $Title } | Select-Object -First 1
    if (-not $window) { throw "No se encontró $Title en este escritorio." }
    [TVWindowPosition]::ShowWindowAsync($window.MainWindowHandle, 9) | Out-Null
    if (-not [TVWindowPosition]::SetWindowPos($window.MainWindowHandle, [IntPtr](-1), $X, $Y, $Width, $Height, 0x0040)) {
        throw "SetWindowPos devolvió $([Runtime.InteropServices.Marshal]::GetLastWin32Error())."
    }
    [TVWindowPosition]::SetForegroundWindow($window.MainWindowHandle) | Out-Null
    Set-Content -LiteralPath $Report -Value "ok:$($window.Id)" -Encoding ASCII
} catch {
    Set-Content -LiteralPath $Report -Value "error:$($_.Exception.Message)" -Encoding UTF8
}
