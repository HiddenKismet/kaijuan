param(
    [switch]$Test,
    [switch]$Shots
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

$env:CGO_ENABLED = "0"
$env:GOTOOLCHAIN = "local"

function Find-Go {
    $cmd = Get-Command go -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }
    if ($env:MDREADER_GO) {
        $p = $env:MDREADER_GO
        if (Test-Path (Join-Path $p "go.exe")) { return (Join-Path $p "go.exe") }
        if (Test-Path (Join-Path $p "bin\go.exe")) { return (Join-Path $p "bin\go.exe") }
        if (Test-Path $p) { return $p }
    }
    $fallback = "D:\admin\desktop\code\pi-desktop\.native-tools\go\bin\go.exe"
    if (Test-Path $fallback) { return $fallback }
    throw "go not found"
}

$go = Find-Go
New-Item -ItemType Directory -Force -Path (Join-Path $root "build") | Out-Null

if ($Test) {
    & $go vet ./...
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    & $go test ./...
    exit $LASTEXITCODE
}

if ($Shots) {
    New-Item -ItemType Directory -Force -Path (Join-Path $root "build\shots") | Out-Null
    New-Item -ItemType Directory -Force -Path (Join-Path $root "build\compare") | Out-Null
    & $go run ./cmd/shots
    exit $LASTEXITCODE
}

function Find-Rsrc {
    $gobin = & $go env GOBIN
    if ($gobin) {
        $p = Join-Path $gobin "rsrc.exe"
        if (Test-Path $p) { return $p }
    }
    $gopath = & $go env GOPATH
    if ($gopath) {
        $p = Join-Path $gopath "bin\rsrc.exe"
        if (Test-Path $p) { return $p }
    }
    $cmd = Get-Command rsrc -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }
    return $null
}

$rsrc = Find-Rsrc
if (-not $rsrc) {
    & $go install github.com/akavel/rsrc@latest
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    $rsrc = Find-Rsrc
}
if (-not $rsrc) { throw "rsrc not found" }
& $rsrc -ico (Join-Path $root "internal\brand\icon.ico") -o (Join-Path $root "rsrc_windows_amd64.syso")
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

& $go build -tags mygo_nowebview -ldflags "-H windowsgui -s -w" -o (Join-Path $root "build\mdreader.exe") .
exit $LASTEXITCODE
