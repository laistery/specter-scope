# Called by Kiro hooks. Appends ONE short line to the event file that Specter Scope reads:
#     {"t":1762500000000,"type":"task-done"}
# Only the kind of event and the time. It never reads standard input, which is where Kiro puts the prompt and tool details,
# so nothing of that can end up in the file. It always exits 0, so a hook can never block Kiro.
param(
    [Parameter(Mandatory = $true)][ValidateSet('prompt', 'task-start', 'task-done', 'stop')][string]$Type,
    [string]$Path = ''
)
try {
    if (-not $Path) { $Path = $env:SPECTER_KIRO_FEED }
    if (-not $Path) { $Path = Join-Path $env:LOCALAPPDATA 'specterscope\kiro-events.jsonl' }
    $dir = Split-Path $Path -Parent
    if ($dir -and -not (Test-Path $dir)) { New-Item -ItemType Directory -Force -Path $dir | Out-Null }
    $ms = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
    $utf8 = New-Object System.Text.UTF8Encoding($false)
    [IO.File]::AppendAllText($Path, ('{"t":' + $ms + ',"type":"' + $Type + '"}' + "`n"), $utf8)
    # keep the file small: past 64 KB keep only the last 100 lines
    if ((Get-Item $Path).Length -gt 65536) {
        $keep = Get-Content $Path -Tail 100
        [IO.File]::WriteAllText($Path, (($keep -join "`n") + "`n"), $utf8)
    }
} catch { }
exit 0
