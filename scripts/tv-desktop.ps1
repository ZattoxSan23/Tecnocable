if (-not ('TVDesktopBridge' -as [type])) {
    Add-Type -TypeDefinition @'
using System;
using System.Text;
using System.Runtime.InteropServices;
public static class TVDesktopBridge {
    public delegate bool WindowCallback(IntPtr handle, IntPtr parameter);
    [StructLayout(LayoutKind.Sequential, CharSet = CharSet.Unicode)]
    public struct StartupInfo {
        public int cb;
        public string reserved;
        public string desktop;
        public string title;
        public int x, y, width, height, xCount, yCount, fill;
        public int flags;
        public short show, reserved2;
        public IntPtr reserved3, input, output, error;
    }
    [StructLayout(LayoutKind.Sequential)]
    public struct ProcessInfo {
        public IntPtr process, thread;
        public int processId, threadId;
    }
    [DllImport("kernel32.dll", CharSet = CharSet.Unicode, SetLastError = true)]
    public static extern bool CreateProcess(string application, string command, IntPtr processAttributes,
        IntPtr threadAttributes, bool inheritHandles, uint flags, IntPtr environment, string directory,
        ref StartupInfo startup, out ProcessInfo info);
    [DllImport("kernel32.dll")] public static extern bool CloseHandle(IntPtr handle);
    [DllImport("user32.dll", SetLastError = true)] public static extern IntPtr OpenDesktop(string name, uint flags, bool inherit, uint access);
    [DllImport("user32.dll", SetLastError = true)] public static extern bool EnumDesktopWindows(IntPtr desktop, WindowCallback callback, IntPtr parameter);
    [DllImport("user32.dll")] public static extern bool CloseDesktop(IntPtr desktop);
    [DllImport("user32.dll")] public static extern int GetWindowText(IntPtr handle, StringBuilder text, int count);
    [DllImport("user32.dll")] public static extern uint GetWindowThreadProcessId(IntPtr handle, out uint processId);
    [DllImport("user32.dll")] public static extern bool ShowWindowAsync(IntPtr handle, int command);
    [DllImport("user32.dll", SetLastError = true)] public static extern bool SetWindowPos(IntPtr handle, IntPtr after,
        int x, int y, int width, int height, uint flags);
}
'@
}

function Get-TVVisibleWindow([string]$Title) {
    $desktop = [TVDesktopBridge]::OpenDesktop('Default', 0, $false, 0x41)
    if ($desktop -eq [IntPtr]::Zero) { throw 'No se pudo consultar el escritorio visible.' }
    $matches = New-Object Collections.Generic.List[object]
    try {
        $callback = [TVDesktopBridge+WindowCallback]{
            param($handle, $parameter)
            $name = New-Object Text.StringBuilder 256
            [TVDesktopBridge]::GetWindowText($handle, $name, 256) | Out-Null
            if ($name.ToString() -eq $Title) {
                [uint32]$windowProcessId = 0
                [TVDesktopBridge]::GetWindowThreadProcessId($handle, [ref]$windowProcessId) | Out-Null
                $matches.Add([pscustomobject]@{ Handle = $handle; ProcessId = $windowProcessId; Title = $Title })
            }
            return $true
        }
        [TVDesktopBridge]::EnumDesktopWindows($desktop, $callback, [IntPtr]::Zero) | Out-Null
    } finally {
        [TVDesktopBridge]::CloseDesktop($desktop) | Out-Null
    }
    return $matches | Select-Object -First 1
}

function Start-TVVisibleProcess([string]$Exe, [string]$Arguments, [string]$WorkingDirectory) {
    $startup = New-Object TVDesktopBridge+StartupInfo
    $startup.cb = [Runtime.InteropServices.Marshal]::SizeOf($startup)
    $startup.desktop = 'WinSta0\Default'
    $process = New-Object TVDesktopBridge+ProcessInfo
    $command = '"' + $Exe + '" ' + $Arguments
    $started = [TVDesktopBridge]::CreateProcess($Exe, $command, [IntPtr]::Zero, [IntPtr]::Zero,
        $false, 0, [IntPtr]::Zero, $WorkingDirectory, [ref]$startup, [ref]$process)
    if (-not $started) { throw "No se pudo iniciar $Exe (Windows $([Runtime.InteropServices.Marshal]::GetLastWin32Error()))." }
    [TVDesktopBridge]::CloseHandle($process.process) | Out-Null
    [TVDesktopBridge]::CloseHandle($process.thread) | Out-Null
    return $process.processId
}

function Show-TVVisibleWindow([string]$Title, [int]$X, [int]$Y, [int]$Width, [int]$Height) {
    $window = Get-TVVisibleWindow $Title
    if (-not $window) { throw "No se encontró la ventana $Title en el escritorio visible." }
    $report = 'T:\.tools\tv-position-' + [guid]::NewGuid().ToString('N') + '.txt'
    $arguments = '-NoProfile -WindowStyle Hidden -ExecutionPolicy Bypass -File "T:\scripts\position-tv-window.ps1"' +
        ' -Title "' + $Title + '" -X ' + $X + ' -Y ' + $Y + ' -Width ' + $Width + ' -Height ' + $Height +
        ' -Report "' + $report + '"'
    Start-TVVisibleProcess 'C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe' $arguments 'T:\' | Out-Null
    for ($attempt = 0; $attempt -lt 30; $attempt++) {
        Start-Sleep -Milliseconds 100
        if (Test-Path -LiteralPath $report) { break }
    }
    if (-not (Test-Path -LiteralPath $report)) { throw "No se confirmó la ventana $Title." }
    $result = Get-Content -LiteralPath $report -Raw
    Remove-Item -LiteralPath $report -Force
    if ($result -notlike 'ok:*') { throw "No se pudo traer al frente $Title`: $result" }
    return $window
}
