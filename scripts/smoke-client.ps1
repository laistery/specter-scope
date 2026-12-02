# Starts the desktop client several times and checks that its window always appears ON SCREEN, and where it was.
# It never touches the mouse or the keyboard.   pwsh scripts/smoke-client.ps1 [-Runs 6]
param([int]$Runs = 6, [string]$Exe = '')
if (-not $Exe) { $Exe = Join-Path (Split-Path $PSScriptRoot -Parent) 'app\specterscope\bin\specterscope.exe' }
if (-not (Test-Path $Exe)) { Write-Output "FAIL: $Exe does not exist (build it first)"; exit 1 }
Add-Type -TypeDefinition @"
using System; using System.Runtime.InteropServices;
public class SmokeWin {
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
  [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int L, T, R, B; }
}
"@ -ErrorAction SilentlyContinue
# without this Windows shows this script coordinates divided by the display scale (960 wide reads as 640)
[void][SmokeWin]::SetProcessDPIAware()

$fails = 0
for ($i = 1; $i -le $Runs; $i++) {
    Get-Process specterscope -ErrorAction SilentlyContinue | Stop-Process -Force
    Start-Sleep -Milliseconds 2500
    $sw = [Diagnostics.Stopwatch]::StartNew()
    $p = Start-Process $Exe -PassThru
    $seen = $null
    while ($sw.Elapsed.TotalSeconds -lt 12 -and -not $seen) {
        Start-Sleep -Milliseconds 150
        $p.Refresh()
        if ($p.HasExited) { break }
        if ($p.MainWindowHandle -ne [IntPtr]::Zero) {
            $r = New-Object SmokeWin+RECT; [void][SmokeWin]::GetWindowRect($p.MainWindowHandle, [ref]$r)
            if ($r.L -gt -15000 -and ($r.R - $r.L) -gt 100) { $seen = $r }
        }
    }
    if (-not $seen) { $fails++; '{0}/{1} FAIL: no on-screen window ({2})' -f $i, $Runs, $(if ($p.HasExited) { 'the program exited' } else { 'still parked off screen after 12 s' }); continue }
    # the first position is only where the window appears; the real test is where it is a few seconds later
    Start-Sleep -Seconds 6
    $p.Refresh()
    $f = New-Object SmokeWin+RECT; [void][SmokeWin]::GetWindowRect($p.MainWindowHandle, [ref]$f)
    $win = Join-Path $env:APPDATA 'specterscope\window.json'
    $want = if (Test-Path $win) { try { Get-Content $win -Raw | ConvertFrom-Json } catch { $null } } else { $null }
    $onScreen = $f.L -gt -15000 -and $f.T -gt -15000
    $same = (-not $want) -or ([math]::Abs($f.L - $want.x) -le 3 -and [math]::Abs($f.T - $want.y) -le 3)
    $firstSeen = [math]::Round($sw.Elapsed.TotalSeconds - 6, 1)
    $note = if ($want) { ' (as saved)' } else { ' (nothing saved)' }
    $w = $f.R - $f.L; $h = $f.B - $f.T
    if ($onScreen -and $same) { "$i/$Runs ok: first seen after ${firstSeen}s, settled at $($f.L),$($f.T) size ${w}x${h}$note" }
    else { $fails++; '{0}/{1} FAIL: settled at {2},{3}; saved position {4},{5}' -f $i, $Runs, $f.L, $f.T, $(if ($want) { $want.x } else { '-' }), $(if ($want) { $want.y } else { '-' }) }
}
if ($fails) { "SMOKE FAIL $fails of $Runs"; exit 1 } else { "SMOKE PASS $Runs of $Runs" }
