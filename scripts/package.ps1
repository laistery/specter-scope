# Builds a portable Windows package:  dist\SpecterScope-<version>-windows-x64.zip
#   pwsh scripts/package.ps1 [-Version 0.2.0]
# The zip holds the program, the licence, the readme and the web demo page. No installer, nothing is written outside the folder it is unzipped to.
param([string]$Version = '0.2.0')
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
$app = Join-Path $root 'app\specterscope'
$dist = Join-Path $root 'dist'
$stage = Join-Path $dist "SpecterScope-$Version"

Get-Process specterscope -ErrorAction SilentlyContinue | Stop-Process -Force
& (Join-Path $app 'sync-page.ps1') | Out-Null

Push-Location $app
try {
    $files = (Get-ChildItem -Filter *.go).Name
    $bad = & gofmt -l $files
    if ($bad) { throw "gofmt: these files are not formatted: $bad" }
    & go vet ./...; if ($LASTEXITCODE) { throw 'go vet failed' }
    & go test -count=1 ./...; if ($LASTEXITCODE) { throw 'go tests failed' }
    $env:GOOS = 'windows'; $env:GOARCH = 'amd64'
    & go build -trimpath -ldflags "-H windowsgui -s -w" -o (Join-Path $app 'bin\specterscope.exe') .
    if ($LASTEXITCODE) { throw 'go build failed' }
} finally { Pop-Location }

if (Test-Path $stage) { Remove-Item $stage -Recurse -Force }
New-Item -ItemType Directory -Force -Path $stage | Out-Null
Copy-Item (Join-Path $app 'bin\specterscope.exe') (Join-Path $stage 'SpecterScope.exe')
Copy-Item (Join-Path $root 'LICENSE') $stage
Copy-Item (Join-Path $root 'README.md') $stage
Copy-Item (Join-Path $root 'web\index.html') (Join-Path $stage 'specter-scope-demo.html')
# the readme shows pictures from docs\img; keep them next to it so they show
New-Item -ItemType Directory -Force -Path (Join-Path $stage 'docs\img') | Out-Null
Copy-Item (Join-Path $root 'docs\img\*.png') (Join-Path $stage 'docs\img')
$zip = Join-Path $dist "SpecterScope-$Version-windows-x64.zip"
if (Test-Path $zip) { Remove-Item $zip }
Compress-Archive -Path (Join-Path $stage '*') -DestinationPath $zip
$hash = (Get-FileHash $zip -Algorithm SHA256).Hash
"{0}  {1:N1} MB" -f $zip, ((Get-Item $zip).Length / 1MB)
"sha256 $hash"
