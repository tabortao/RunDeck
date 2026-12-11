# Builds the per-user MSI with the WiX Toolset 3.14 (D:\Code-E\WixTools314).
# Called by build.ps1 -Installer. ASCII only: Windows PowerShell reads this
# file as ANSI without a BOM.
param(
    [string]$Version = "1.0.0",
    [string]$Wix = "D:\Code-E\WixTools314"
)

$ErrorActionPreference = "Stop"
$here = Split-Path -Parent $MyInvocation.MyCommand.Path
$root = Split-Path -Parent $here
$dist = Join-Path $root "dist"
$obj = Join-Path $here "obj"

$candle = Join-Path $Wix "candle.exe"
$light = Join-Path $Wix "light.exe"
if (-not (Test-Path $candle) -or -not (Test-Path $light)) {
    throw "WiX not found in $Wix (candle.exe / light.exe)"
}
$exe = Join-Path $dist "RunDeck.exe"
if (-not (Test-Path $exe)) {
    throw "dist\RunDeck.exe is missing: build it first"
}

# candle and light resolve the relative paths in the .wxs from here.
Push-Location $here
try {
New-Item -ItemType Directory -Force -Path $obj | Out-Null
New-Item -ItemType Directory -Force -Path $dist | Out-Null

$wixobj = Join-Path $obj "RunDeck.wixobj"
$msi = Join-Path $dist ("RunDeck-{0}-x64.msi" -f $Version)

& $candle -nologo -arch x64 "-dVersion=$Version" -out $wixobj (Join-Path $here "RunDeck.wxs")
if ($LASTEXITCODE -ne 0) { throw "candle failed ($LASTEXITCODE)" }

& $light -nologo -sval -ext WixUIExtension -cultures:zh-CN -out $msi $wixobj
if ($LASTEXITCODE -ne 0) {
    # Older WiX builds lack the zh-CN UI strings: fall back to the default.
    & $light -nologo -sval -ext WixUIExtension -out $msi $wixobj
    if ($LASTEXITCODE -ne 0) { throw "light failed ($LASTEXITCODE)" }
}

$size = "{0:N1} MB" -f ((Get-Item $msi).Length / 1MB)
Write-Host ("MSI: dist\{0} ({1})" -f (Split-Path -Leaf $msi), $size)
} finally { Pop-Location }
