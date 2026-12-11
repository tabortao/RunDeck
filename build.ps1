# RunDeck build script. Output goes to dist\ only.
#
#   .\build.ps1                 dist\RunDeck.exe (no console window)
#   .\build.ps1 -Console        a debug build that keeps a console for panics
#   .\build.ps1 -Installer      also builds dist\RunDeck-<version>-x64.msi
#   .\build.ps1 -TestApps       also builds the demo app into dev\bin\
#   .\build.ps1 -All            exe + msi + demo
param(
    [switch]$Console,
    [switch]$Installer,
    [switch]$TestApps,
    [switch]$All
)
if ($All) { $Installer = $true; $TestApps = $true }

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

# MyGo 1.0 needs Go 1.27+. GOTOOLCHAIN makes go fetch the official toolchain
# when the local 1.27.4 install is incomplete.
$env:GOTOOLCHAIN = "go1.27.4"

$dist = Join-Path $root "dist"
New-Item -ItemType Directory -Force -Path $dist | Out-Null
# Windows keeps the old exe as "RunDeck.exe~" when it is rebuilt while
# running; drop those leftovers.
foreach ($old in Get-ChildItem $dist -Filter "*~" -File -ErrorAction SilentlyContinue) {
    try { Remove-Item -LiteralPath $old.FullName -Force -ErrorAction Stop } catch { }
}

$version = (Select-String -Path (Join-Path $root "src\main.go") -Pattern 'const version = "([^"]+)"').Matches[0].Groups[1].Value
$out = Join-Path $dist "RunDeck.exe"

# The exe icon and version stamp live in a .syso next to the sources, which
# go build picks up. Regenerate it when it is missing.
$syso = Join-Path $root "src\rsrc_windows_amd64.syso"
if (-not (Test-Path $syso)) {
    Write-Host "生成 exe 图标与版本资源 ..."
    & go run ./dev/icongen
    if ($LASTEXITCODE -ne 0) { throw "图标生成失败" }
    $winres = Join-Path (& go env GOPATH) "bin\go-winres.exe"
    if (-not (Test-Path $winres)) { $winres = "go-winres" }
    Push-Location (Join-Path $root "src")
    & $winres simply --arch amd64 --icon ../assets/rundeck.ico --manifest gui `
        --product-name RunDeck --file-description "RunDeck - Web 应用启动管理器" `
        --product-version $version --file-version $version --copyright "RunDeck" --out rsrc
    $rc = $LASTEXITCODE
    Pop-Location
    if ($rc -ne 0) {
        throw "写入 exe 资源失败：请先执行 go install github.com/tc-hib/go-winres@latest"
    }
}

$ldflags = "-H windowsgui -s -w"
if ($Console) { $ldflags = "" }

Write-Host "构建 RunDeck v$version ..."
& go build -trimpath -ldflags $ldflags -o $out ./src
if ($LASTEXITCODE -ne 0) { throw "构建失败（退出码 $LASTEXITCODE）" }

if ($TestApps) {
    $bin = Join-Path $root "dev\bin"
    New-Item -ItemType Directory -Force -Path $bin | Out-Null
    & go build -o (Join-Path $bin "demo.exe") ./dev/demo
    if ($LASTEXITCODE -ne 0) { throw "演示程序构建失败" }
    Write-Host "演示程序：dev\bin\demo.exe"
}

if ($Installer) {
    & (Join-Path $root "installer\build-msi.ps1") -Version $version
    if ($LASTEXITCODE -ne 0) { throw "安装包构建失败" }
}

$size = "{0:N1} MB" -f ((Get-Item $out).Length / 1MB)
Write-Host "完成：dist\RunDeck.exe（$size）"
