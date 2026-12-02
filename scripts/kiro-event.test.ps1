# Tests for kiro-event.ps1.   pwsh scripts/kiro-event.test.ps1
$script = Join-Path $PSScriptRoot 'kiro-event.ps1'
$tmp = Join-Path ([IO.Path]::GetTempPath()) ('kiro-event-test-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force -Path $tmp | Out-Null
$results = @()
function Check($name, [scriptblock]$fn) {
    $ok = $false; $info = ''
    try { $r = & $fn; $ok = ($r -eq $true); if (-not $ok) { $info = [string]$r } } catch { $info = 'threw ' + $_.Exception.Message }
    $script:results += [pscustomobject]@{ Name = $name; Ok = $ok; Info = $info }
}

try {
    Check 'each event kind writes one well-formed line the app accepts' {
        $f = Join-Path $tmp 'a\feed.jsonl'
        foreach ($t in 'prompt', 'task-start', 'task-done', 'stop') { & pwsh -NoProfile -File $script -Type $t -Path $f | Out-Null; if ($LASTEXITCODE -ne 0) { return "exit code $LASTEXITCODE for $t" } }
        $lines = Get-Content $f
        if ($lines.Count -ne 4) { return "expected 4 lines, got $($lines.Count)" }
        foreach ($l in $lines) { if ($l -notmatch '^\{"t":\d{13},"type":"(prompt|task-start|task-done|stop)"\}$') { return "bad line: $l" } }
        $now = [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
        $t0 = [int64]([regex]::Match($lines[0], '"t":(\d+)').Groups[1].Value)
        if ([math]::Abs($now - $t0) -gt 60000) { return 'timestamp is not now' }
        $true
    }
    Check 'the file has no byte order mark and uses plain line feeds' {
        $f = Join-Path $tmp 'b.jsonl'
        & pwsh -NoProfile -File $script -Type stop -Path $f | Out-Null
        $b = [IO.File]::ReadAllBytes($f)
        if ($b[0] -eq 0xEF) { return 'has a BOM' }
        if ($b -contains 13) { return 'has carriage returns' }
        $true
    }
    Check 'it never reads standard input: a prompt piped in does not end up in the file' {
        $f = Join-Path $tmp 'c.jsonl'
        'SECRET-PROMPT-TEXT {"tool":"write","path":"C:\\private\\file.txt"}' | & pwsh -NoProfile -File $script -Type prompt -Path $f | Out-Null
        $txt = Get-Content $f -Raw
        if ($txt -match 'SECRET|private|tool|write') { return "leaked: $txt" }
        $true
    }
    Check 'an unknown kind is refused and writes nothing' {
        $f = Join-Path $tmp 'd.jsonl'
        & pwsh -NoProfile -File $script -Type 'rm -rf' -Path $f 2>$null | Out-Null
        if (Test-Path $f) { return 'a file was written for a bad kind' }
        $true
    }
    Check 'an unwritable path still exits 0, so a hook can never block Kiro' {
        & pwsh -NoProfile -File $script -Type stop -Path 'Z:\no\such\drive\feed.jsonl' | Out-Null
        if ($LASTEXITCODE -ne 0) { return "exit code $LASTEXITCODE" }
        $true
    }
    Check 'past 64 KB the file is cut down to its last 100 lines' {
        $f = Join-Path $tmp 'e.jsonl'
        $line = '{"t":1762500000000,"type":"stop"}'
        [IO.File]::WriteAllText($f, ((1..3000 | ForEach-Object { $line }) -join "`n") + "`n")
        if ((Get-Item $f).Length -le 65536) { return 'setup: file not big enough' }
        & pwsh -NoProfile -File $script -Type task-done -Path $f | Out-Null
        $n = (Get-Content $f).Count
        if ($n -gt 101 -or $n -lt 50) { return "kept $n lines" }
        if ((Get-Content $f -Tail 1) -notmatch 'task-done') { return 'the newest line was lost' }
        $true
    }
} finally { Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue }

foreach ($r in $results) { ($(if ($r.Ok) { '[OK] ' } else { '[FAIL] ' })) + $r.Name + $(if ($r.Info) { ' -> ' + $r.Info } else { '' }) }
$fails = ($results | Where-Object { -not $_.Ok }).Count
'KIRO-EVENT SELFTEST ' + $(if ($fails) { 'FAIL ' } else { 'PASS ' }) + ($results.Count - $fails) + '/' + $results.Count
if ($fails) { exit 1 } else { exit 0 }
