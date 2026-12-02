# Shows which process of the running client uses the CPU (the program itself, or one of the web view's processes).
#   pwsh scripts/cpu-by-process.ps1 [-Seconds 10]
param([int]$Seconds = 10)
$root = Get-Process specterscope -ErrorAction SilentlyContinue | Select-Object -First 1
if (-not $root) { 'the client is not running'; exit 1 }
function Tree($rootId) {
    $all = Get-CimInstance Win32_Process
    $ids = New-Object System.Collections.Generic.HashSet[int]
    [void]$ids.Add($rootId)
    $grew = $true
    while ($grew) { $grew = $false; foreach ($p in $all) { if ($ids.Contains([int]$p.ParentProcessId) -and $ids.Add([int]$p.ProcessId)) { $grew = $true } } }
    $all | Where-Object { $ids.Contains([int]$_.ProcessId) }
}
$procs = Tree $root.Id
$before = @{}
foreach ($p in $procs) { $g = Get-Process -Id $p.ProcessId -ErrorAction SilentlyContinue; if ($g) { $before[$p.ProcessId] = $g.TotalProcessorTime.TotalSeconds } }
Start-Sleep -Seconds $Seconds
foreach ($p in $procs) {
    $g = Get-Process -Id $p.ProcessId -ErrorAction SilentlyContinue
    if (-not $g) { continue }
    $kind = if ($p.CommandLine -match '--type=([a-z-]+)') { $Matches[1] } elseif ($p.Name -eq 'specterscope.exe') { 'the program (Go)' } else { 'web view main' }
    '{0,-18} pid {1,6}  {2,5:N1}% of one core  {3,4} MB' -f $kind, $p.ProcessId, (($g.TotalProcessorTime.TotalSeconds - $before[$p.ProcessId]) / $Seconds * 100), [math]::Round($g.WorkingSet64 / 1MB)
}
