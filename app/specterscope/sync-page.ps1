# Copies the page into the client and adds the two things only the desktop host needs:
# the Wails runtime (its drag handling) and a full-window layer that is draggable and opens the right-click menu.
# Run from app\specterscope.  Usage: .\sync-page.ps1
$src = Join-Path $PSScriptRoot '..\..\web\index.html'
$dst = Join-Path $PSScriptRoot 'frontend\dist\index.html'
$s = [IO.File]::ReadAllText($src)
$marker = '<div id="sr" aria-live="polite"></div>'
if (-not $s.Contains($marker)) { throw 'marker not found in the page' }
$add = '<script type="module" src="/wails/runtime.js"></script>' + "`n" +
       '<div id="drag" style="position:fixed;left:0;top:0;width:100%;height:100%;--wails-draggable:drag;--custom-contextmenu:main"></div>' + "`n"
[IO.File]::WriteAllText($dst, $s.Replace($marker, $add + $marker))
"synced " + (Get-Item $dst).Length + " bytes"
# the settings page for other gateways is copied as it is (no Wails runtime needed: it only calls /api/gateways)
Copy-Item (Join-Path $PSScriptRoot '..\..\web\gateways.html') (Join-Path $PSScriptRoot 'frontend\dist\gateways.html') -Force
"copied gateways.html"
