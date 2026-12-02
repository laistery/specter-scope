# Makes the pictures used by the README and the submission: docs\img\*.png, from the page itself in headless Chrome.
#   pwsh scripts/make-screenshots.ps1
$root = Split-Path $PSScriptRoot -Parent
$out = Join-Path $root 'docs\img'
New-Item -ItemType Directory -Force -Path $out | Out-Null
Add-Type -AssemblyName System.Drawing

function Find-Chrome {
    $c = @($env:CHROME_PATH)
    $pw = Join-Path $env:LOCALAPPDATA 'ms-playwright'
    if (Test-Path $pw) { $c += Get-ChildItem $pw -Recurse -Filter chrome.exe -ErrorAction SilentlyContinue | Select-Object -ExpandProperty FullName }
    $c += "$env:ProgramFiles\Google\Chrome\Application\chrome.exe", "${env:ProgramFiles(x86)}\Google\Chrome\Application\chrome.exe", "$env:ProgramFiles\Microsoft\Edge\Application\msedge.exe",
          "$env:ProgramFiles\Google\Chrome Beta\Application\chrome.exe", "${env:ProgramFiles(x86)}\Google\Chrome Beta\Application\chrome.exe"
    $c | Where-Object { $_ -and (Test-Path $_) } | Select-Object -First 1
}
$chrome = Find-Chrome
if (-not $chrome) { 'no Chrome or Edge found (set CHROME_PATH)'; exit 1 }
$page = 'file:///' + ((Join-Path $root 'web\index.html') -replace '\\', '/')

# One picture: a grid of the page in iframes of an exact size, cropped to the grid.
function Grid($name, $cols, $fw, $fh, $queries) {
    $rows = [math]::Ceiling($queries.Count / $cols)
    $w = $cols * $fw; $h = $rows * $fh
    $cells = ($queries | ForEach-Object { "<iframe width='$fw' height='$fh' src='$page`?$_&t=2&motion=calm&help=0'></iframe>" }) -join ''
    $html = "<!doctype html><meta charset='utf-8'><body style='margin:0;background:#0b0710;line-height:0'><style>iframe{border:0;display:inline-block}</style>$cells"
    $tmp = Join-Path ([IO.Path]::GetTempPath()) "grid-$name.html"
    [IO.File]::WriteAllText($tmp, $html)
    $raw = Join-Path ([IO.Path]::GetTempPath()) "grid-$name.png"
    & $chrome --headless=new --disable-gpu --no-sandbox --hide-scrollbars --allow-file-access-from-files "--window-size=$($w + 22),$($h + 98)" --virtual-time-budget=15000 "--screenshot=$raw" ('file:///' + ($tmp -replace '\\', '/')) 2>$null | Out-Null
    $src = [System.Drawing.Image]::FromFile($raw)
    $bmp = New-Object System.Drawing.Bitmap $w, $h
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    $g.DrawImage($src, (New-Object System.Drawing.Rectangle 0, 0, $w, $h), (New-Object System.Drawing.Rectangle 0, 0, $w, $h), [System.Drawing.GraphicsUnit]::Pixel)
    $dest = Join-Path $out "$name.png"
    $bmp.Save($dest, [System.Drawing.Imaging.ImageFormat]::Png)
    $g.Dispose(); $bmp.Dispose(); $src.Dispose()
    '{0}  {1}x{2}  {3:N0} KB' -f $dest, $w, $h, ((Get-Item $dest).Length / 1KB)
}

Grid 'skins' 4 410 330 @('skin=pumpkin&state=awake', 'skin=cat&state=awake', 'skin=mummy&state=awake', 'skin=gingerbread&state=awake')
Grid 'states' 3 410 330 @('skin=pumpkin&state=asleep', 'skin=pumpkin&state=awake', 'skin=pumpkin&state=uneasy', 'skin=pumpkin&state=alarm', 'skin=pumpkin&state=ghost', 'skin=pumpkin&state=offline')
$v = @()
foreach ($s in @(@('pumpkin', 'orange', 'white', 'blue', 'cursed'), @('cat', 'black', 'white', 'tabby', 'violet'), @('mummy', 'linen', 'gold', 'frost', 'blood'), @('gingerbread', 'classic', 'chocolate', 'matcha', 'berry'))) {
    foreach ($c in $s[1..4]) { $v += "skin=$($s[0])&variant=$c&state=awake" }
}
Grid 'colours' 4 410 330 $v
Grid 'small' 6 160 180 @('view=small&skin=pumpkin&state=asleep', 'view=small&skin=pumpkin&state=awake', 'view=small&skin=cat&state=uneasy', 'view=small&skin=mummy&state=alarm', 'view=small&skin=pumpkin&state=ghost', 'view=small&skin=gingerbread&state=offline')
