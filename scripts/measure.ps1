# Measures what the desktop client costs while it runs: CPU and memory of the program plus its web view processes.
#   pwsh scripts/measure.ps1 [-Seconds 20]
# It forces a state through the SPECTER_QUERY option, so it does not depend on what the gateway is doing. It never touches the mouse.
param([int]$Seconds = 20, [string]$Exe = '')
if (-not $Exe) { $Exe = Join-Path (Split-Path $PSScriptRoot -Parent) 'app\specterscope\bin\specterscope.exe' }
if (-not (Test-Path $Exe)) { Write-Output "FAIL: $Exe does not exist (build it first)"; exit 1 }

$scenarios = @(
    @{ Name = 'baseline: one frame, then stopped';  Query = 'dev=1&freeze=1&state=asleep' },
    @{ Name = 'asleep, Calm (the usual idle look)'; Query = 'state=asleep&motion=calm' },
    @{ Name = 'working, Calm';                      Query = 'state=awake&motion=calm' },
    @{ Name = 'working, Show (biggest motion)';     Query = 'state=awake&motion=show&fxhold=pulse' },
    @{ Name = 'possessed, Lively (wisps)';          Query = 'state=ghost&motion=lively' }
)
$cores = [Environment]::ProcessorCount

function Tree($rootId) {
    $all = Get-CimInstance Win32_Process
    $ids = New-Object System.Collections.Generic.HashSet[int]
    [void]$ids.Add($rootId)
    $grew = $true
    while ($grew) { $grew = $false; foreach ($p in $all) { if ($ids.Contains([int]$p.ParentProcessId) -and $ids.Add([int]$p.ProcessId)) { $grew = $true } } }
    $ids
}
# CPU seconds per process id. Only processes present at both readings are compared, so a process that
# starts in between cannot add its whole lifetime to the result.
function Read-Cpu($ids) {
    $h = @{}
    foreach ($id in $ids) { $p = Get-Process -Id $id -ErrorAction SilentlyContinue; if ($p) { $h[$id] = $p.TotalProcessorTime.TotalSeconds } }
    $h
}
function Mem-Of($ids) {
    $m = 0L
    foreach ($id in $ids) { $p = Get-Process -Id $id -ErrorAction SilentlyContinue; if ($p) { $m += $p.WorkingSet64 } }
    $m
}

$rows = @()
foreach ($s in $scenarios) {
    Get-Process specterscope -ErrorAction SilentlyContinue | Stop-Process -Force
    Start-Sleep -Milliseconds 2500
    $env:SPECTER_QUERY = $s.Query
    $p = Start-Process $Exe -PassThru
    $env:SPECTER_QUERY = ''
    Start-Sleep -Seconds 9                                   # let it settle: placement, first frames
    $ids = Tree $p.Id
    $a = Read-Cpu $ids
    Start-Sleep -Seconds $Seconds
    $now = Tree $p.Id
    $b = Read-Cpu $now
    $delta = 0.0
    foreach ($id in $a.Keys) { if ($b.ContainsKey($id)) { $delta += $b[$id] - $a[$id] } }
    $oneCore = $delta / $Seconds * 100
    $rows += [pscustomobject]@{ Scenario = $s.Name; 'CPU % of one core' = [math]::Round($oneCore, 1); 'CPU % of the machine' = [math]::Round($oneCore / $cores, 2); 'Memory MB' = [math]::Round((Mem-Of $now) / 1MB); Processes = $now.Count }
}
Get-Process specterscope -ErrorAction SilentlyContinue | Stop-Process -Force
"measured over $Seconds s each, $cores logical cores (memory is working set, so shared pages are counted in each process)"
foreach ($r in $rows) { '{0,-40} CPU {1,5}% of one core ({2}% of the machine), {3} MB, {4} processes' -f $r.Scenario, $r.'CPU % of one core', $r.'CPU % of the machine', $r.'Memory MB', $r.Processes }
