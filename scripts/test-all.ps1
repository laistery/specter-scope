# Runs every automated check in the project and prints one line per suite.
#   pwsh scripts/test-all.ps1               everything
#   pwsh scripts/test-all.ps1 -Only page    one suite: page | bridge | go | mcp | kiro
# Exit code is 0 only if every suite that ran passed.
param([ValidateSet('all', 'page', 'bridge', 'go', 'mcp', 'kiro')][string]$Only = 'all')

$root = Split-Path $PSScriptRoot -Parent
$results = @()

function Add-Result($name, $ok, $detail) { $script:results += [pscustomobject]@{ Suite = $name; Ok = $ok; Detail = $detail } }

function Find-Chrome {
    $candidates = @($env:CHROME_PATH)
    $pw = Join-Path $env:LOCALAPPDATA 'ms-playwright'
    if (Test-Path $pw) { $candidates += Get-ChildItem $pw -Recurse -Filter chrome.exe -ErrorAction SilentlyContinue | Select-Object -ExpandProperty FullName }
    $candidates += "$env:ProgramFiles\Google\Chrome\Application\chrome.exe", "${env:ProgramFiles(x86)}\Google\Chrome\Application\chrome.exe",
                   "$env:ProgramFiles\Microsoft\Edge\Application\msedge.exe", "${env:ProgramFiles(x86)}\Microsoft\Edge\Application\msedge.exe",
                   "$env:ProgramFiles\Google\Chrome Beta\Application\chrome.exe", "${env:ProgramFiles(x86)}\Google\Chrome Beta\Application\chrome.exe"
    $candidates | Where-Object { $_ -and (Test-Path $_) } | Select-Object -First 1
}

if ($Only -in 'all', 'page') {
    $chrome = Find-Chrome
    if (-not $chrome) { Add-Result 'page' $false 'no Chrome or Edge found (set CHROME_PATH)' }
    else {
        $url = 'file:///' + ((Join-Path $root 'web\index.html') -replace '\\', '/') + '?selftest=1'
        $dom = & $chrome --headless=new --disable-gpu --no-sandbox --window-size=700,600 --virtual-time-budget=20000 --dump-dom $url 2>$null | Out-String
        $m = [regex]::Match($dom, 'id="selftest"[^>]*>([\s\S]*?)</div>')
        $text = if ($m.Success) { $m.Groups[1].Value.Trim() } else { 'no result found in the page' }
        Add-Result 'page' ($text -match '^SELFTEST PASS') ($text -replace '&gt;', '>' -replace '&amp;', '&')
    }
}

if ($Only -in 'all', 'bridge') {
    $out = & node (Join-Path $root 'bridge\magpie-bridge.mjs') --selftest 2>&1 | Out-String
    $last = ($out -split "`r?`n" | Where-Object { $_ -match 'SELFTEST' } | Select-Object -Last 1)
    Add-Result 'bridge' ($LASTEXITCODE -eq 0 -and $last -match 'PASS') $last
}

if ($Only -in 'all', 'go') {
    Push-Location (Join-Path $root 'app\specterscope')
    try {
        $out = & go test -count=1 ./... 2>&1 | Out-String
        $ok = ($LASTEXITCODE -eq 0)
        Add-Result 'go' $ok (($out -split "`r?`n" | Where-Object { $_.Trim() } | Select-Object -Last 3) -join ' | ')
    } finally { Pop-Location }
}

if ($Only -in 'all', 'mcp') {
    $t = Join-Path $root 'mcp\selftest.mjs'
    if (Test-Path $t) {
        $out = & node $t 2>&1 | Out-String
        $last = ($out -split "`r?`n" | Where-Object { $_ -match 'SELFTEST' } | Select-Object -Last 1)
        Add-Result 'mcp' ($LASTEXITCODE -eq 0 -and $last -match 'PASS') $last
    } elseif ($Only -eq 'mcp') { Add-Result 'mcp' $false 'mcp\selftest.mjs is missing' }
}

if ($Only -in 'all', 'kiro') {
    $t = Join-Path $root 'scripts\kiro-event.test.ps1'
    if (Test-Path $t) {
        $out = & pwsh -NoProfile -File $t 2>&1 | Out-String
        $last = ($out -split "`r?`n" | Where-Object { $_ -match 'SELFTEST' } | Select-Object -Last 1)
        Add-Result 'kiro' ($LASTEXITCODE -eq 0 -and $last -match 'PASS') $last
    } elseif ($Only -eq 'kiro') { Add-Result 'kiro' $false 'scripts\kiro-event.test.ps1 is missing' }
}

$results | ForEach-Object { '{0,-7} {1}  {2}' -f $_.Suite, $(if ($_.Ok) { 'PASS' } else { 'FAIL' }), $_.Detail }
if ($results | Where-Object { -not $_.Ok }) { exit 1 } else { exit 0 }
