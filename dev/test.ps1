# Runs RunDeck's tests with the same toolchain as the build.
# Usage:
#   dev\test.ps1              all tests
#   dev\test.ps1 -Run View    only tests matching a pattern, verbose
param([string]$Run = "")

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $root
$env:GOTOOLCHAIN = "go1.27.4"

if ($Run) {
    & go test -timeout 180s -run $Run -v ./src
} else {
    & go test -timeout 180s ./src
}
exit $LASTEXITCODE
