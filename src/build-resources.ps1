<#
.SYNOPSIS
  Builds src/rsrc_windows_amd64.syso: icon + manifest + VERSIONINFO (file properties).
.DESCRIPTION
  One source of truth: the version is `const Version` and the product name is `const AppName` in src/sys.go.
  The manifest (assets/app.manifest) and the icon (assets/vexora.ico) are embedded as they are; only the
  manifest's assemblyIdentity version is set to the same version.

  Default = dry run: builds the syso in %TEMP%\vexora-winres and says whether src/ is up to date (exit 1 if not).
  -Apply copies it to src/rsrc_windows_amd64.syso. Undo: git checkout -- src/rsrc_windows_amd64.syso

  Needs go-winres (github.com/tc-hib/go-winres) on PATH or in D:\Cache\go\bin. Install (keeps C: clean):
    $env:GOBIN='D:\Cache\go\bin'; $env:GOMODCACHE='D:\Cache\go\mod'; go install github.com/tc-hib/go-winres@v0.3.3
.EXAMPLE
  .\build-resources.ps1          # check
  .\build-resources.ps1 -Apply   # write src/rsrc_windows_amd64.syso, then go build as usual
#>
param([switch]$Apply, [string]$WinRes)
$ErrorActionPreference = 'Stop'

$Company     = 'Halkin Work'
$Description = 'VEXORA — Windows/CS2 optimizer'
$Copyright   = '© 2026 Halkin Work'
$ExeName     = 'Vexora.exe'

$src    = $PSScriptRoot
$assets = Join-Path (Split-Path $src -Parent) 'assets'
$target = Join-Path $src 'rsrc_windows_amd64.syso'

function Get-GoConst([string]$name) {
    $m = Select-String -Path (Join-Path $src 'sys.go') -Pattern ('^const ' + $name + ' = "([^"]+)"') | Select-Object -First 1
    if (-not $m) { throw "const $name not found in src/sys.go" }
    $m.Matches[0].Groups[1].Value
}
$ver     = Get-GoConst 'Version'   # e.g. 2.1.0-dev
$product = Get-GoConst 'AppName'
if ($ver -notmatch '^(\d+)\.(\d+)\.(\d+)([-+].*)?$') { throw "Version '$ver' is not MAJOR.MINOR.PATCH[-suffix]" }
$num = '{0}.{1}.{2}.0' -f $Matches[1], $Matches[2], $Matches[3]   # numeric FILEVERSION needs 4 parts
$pre = [bool]$Matches[4]

if (-not $WinRes) {
    $cmd = Get-Command go-winres -ErrorAction SilentlyContinue
    $WinRes = if ($cmd) { $cmd.Source } else { 'D:\Cache\go\bin\go-winres.exe' }
}
if (-not (Test-Path $WinRes)) { throw "go-winres not found ($WinRes). Install: see the header of this script." }

# go-winres resolves file names relative to the json, so everything goes into one work folder.
$work = Join-Path $env:TEMP 'vexora-winres'
New-Item -ItemType Directory -Force $work | Out-Null
$utf8 = New-Object System.Text.UTF8Encoding($false)

Copy-Item (Join-Path $assets 'vexora.ico') (Join-Path $work 'vexora.ico') -Force
$manifest = [IO.File]::ReadAllText((Join-Path $assets 'app.manifest'))
$manifest = [regex]::Replace($manifest, '(<assemblyIdentity[^>]*\bversion=")[^"]*(")', "`${1}$num`${2}")
[IO.File]::WriteAllText((Join-Path $work 'app.manifest'), $manifest, $utf8)

$fixed = [ordered]@{ file_version = $num; product_version = $num }
if ($pre) { $fixed.flags = 'Prerelease' }
$cfg = [ordered]@{
    RT_GROUP_ICON = [ordered]@{ APP  = [ordered]@{ '0000' = 'vexora.ico' } }
    RT_MANIFEST   = [ordered]@{ '#1' = [ordered]@{ '0409' = 'app.manifest' } }
    RT_VERSION    = [ordered]@{ '#1' = [ordered]@{ '0000' = [ordered]@{
        fixed = $fixed
        info  = [ordered]@{ '0409' = [ordered]@{
            CompanyName      = $Company
            FileDescription  = $Description
            FileVersion      = $ver
            InternalName     = 'Vexora'
            LegalCopyright   = $Copyright
            OriginalFilename = $ExeName
            ProductName      = $product
            ProductVersion   = $ver
        } }
    } } }
}
$json = Join-Path $work 'winres.json'
[IO.File]::WriteAllText($json, ($cfg | ConvertTo-Json -Depth 10), $utf8)

$out = Join-Path $work 'rsrc'
& $WinRes make --in $json --out $out --arch amd64
if ($LASTEXITCODE -ne 0) { throw "go-winres failed ($LASTEXITCODE)" }
$built = "${out}_windows_amd64.syso"

$same = (Test-Path $target) -and ((Get-FileHash $built).Hash -eq (Get-FileHash $target).Hash)
Write-Host ("{0} {1} (file/product version {2}, numeric {3}{4})" -f $product, $Description, $ver, $num, $(if ($pre) { ', Prerelease' } else { '' }))
if ($same) { Write-Host "up to date: $target"; exit 0 }
if ($Apply) {
    Copy-Item $built $target -Force
    Write-Host "written: $target  (undo: git checkout -- src/rsrc_windows_amd64.syso)"
} else {
    Write-Host "out of date: $target  -> run with -Apply"
    exit 1
}
