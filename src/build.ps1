#requires -Version 5.1
<#
.SYNOPSIS
    构建 AntigravityCN Windows 桌面应用。

.DESCRIPTION
    依次组装 preload 脚本、运行测试与原生 UI 检查，然后调用 go tool mygo 生成
    out\<platform>\AntigravityCN.exe。默认跳过 NSIS 安装包，保持便携版输出。

.PARAMETER SkipTests
    跳过 Go 测试、mygo vet 检查与 JS 汉化引擎测试。

.PARAMETER SkipPreload
    跳过由 patches/src/preload 模块重新组装 patches/preload.js。

.PARAMETER Installer
    同时生成 NSIS 安装包（需要 makensis；缺失时 mygo 会尝试下载）。

.PARAMETER DebugBuild
    使用 mygo 调试构建（保留开发特性）。

.PARAMETER Platform
    目标平台，仅支持 windows/amd64 与 windows/arm64，默认 windows/amd64。

.PARAMETER Version
    覆盖 mygo.json 中的版本号，仅影响本次构建产物。

.PARAMETER Out
    覆盖 mygo.json 中的输出目录（相对路径以 src 为基准）。默认使用 mygo.json 的 out。

.EXAMPLE
    .\build.ps1

.EXAMPLE
    .\build.ps1 -SkipTests -Installer

.EXAMPLE
    .\build.ps1 -Platform windows/arm64 -Version 5.0.1
#>
[CmdletBinding()]
param(
    [switch]$SkipTests,
    [switch]$SkipPreload,
    [switch]$Installer,
    [switch]$DebugBuild,
    [ValidateSet('windows/amd64', 'windows/arm64')]
    [string]$Platform = 'windows/amd64',
    [string]$Version = '',
    [string]$Out = ''
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
$OutputEncoding = [System.Text.Encoding]::UTF8

$projectDir = $PSScriptRoot
$preloadOutFile = Join-Path $projectDir 'patches\preload.js'

function Write-Step {
    param([Parameter(Mandatory)][string]$Message)
    Write-Host ''
    Write-Host "==> $Message" -ForegroundColor Cyan
}

function Invoke-Native {
    param(
        [Parameter(Mandatory)][string]$FilePath,
        [string[]]$ArgumentList = @()
    )
    & $FilePath @ArgumentList
    if ($LASTEXITCODE -ne 0) {
        throw "命令执行失败（退出码 $LASTEXITCODE）: $FilePath $($ArgumentList -join ' ')"
    }
}

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    throw '未找到 Go 工具链，请先安装 Go 1.27 或更高版本并加入 PATH。'
}

$node = Get-Command node -ErrorAction SilentlyContinue

Push-Location $projectDir
try {
    if (-not $SkipPreload) {
        Write-Step '组装 patches/preload.js'
        if ($node) {
            Invoke-Native 'node' @('scripts/build_preload.js')
        }
        elseif (Test-Path -LiteralPath $preloadOutFile) {
            Write-Warning '未找到 Node.js，跳过重新组装，使用已提交的 patches/preload.js。'
        }
        else {
            throw '未找到 Node.js，且 patches/preload.js 不存在，无法继续构建。'
        }
    }

    if (-not $SkipTests) {
        Write-Step '执行 Go 单元测试'
        Invoke-Native 'go' @('test', './...')

        Write-Step '执行 MyGo 原生 UI 检查'
        Invoke-Native 'go' @('tool', 'mygo', 'vet')

        Write-Step '执行汉化引擎测试'
        if ($node) {
            Invoke-Native 'node' @('scripts/test_engine.js')
        }
        else {
            Write-Warning '未找到 Node.js，跳过 scripts/test_engine.js。'
        }
    }

    Write-Step "构建应用（$Platform）"
    $buildArgs = @('tool', 'mygo', 'build', '-platform', $Platform)
    if (-not $Installer) {
        $buildArgs += '-skip-installer'
    }
    if ($DebugBuild) {
        $buildArgs += '-debug'
    }
    if ($Version) {
        $buildArgs += @('-version', $Version)
    }
    $outRoot = if ($Out) { $Out } else { 'out' }
    if (-not [System.IO.Path]::IsPathRooted($outRoot)) {
        $outRoot = Join-Path $projectDir $outRoot
    }
    if ($Out) {
        $buildArgs += @('-o', $Out)
    }
    $defaultOut = Join-Path $projectDir 'out'
    if (([System.IO.Path]::GetFullPath($outRoot)).TrimEnd('\') -ieq $defaultOut.TrimEnd('\') -and
        (Get-Process -Name 'AntigravityCN' -ErrorAction SilentlyContinue)) {
        throw '检测到 AntigravityCN 正在运行，请先关闭应用后再构建，否则输出目录会被占用。'
    }
    Invoke-Native 'go' $buildArgs

    $outDir = Join-Path $outRoot ("{0}" -f ($Platform -replace '/', '-'))
    $exePath = Join-Path $outDir 'AntigravityCN.exe'
    if (-not (Test-Path -LiteralPath $exePath)) {
        throw "构建完成但未找到输出文件: $exePath"
    }
    $sizeMB = [math]::Round((Get-Item -LiteralPath $exePath).Length / 1MB, 2)
    Write-Host ''
    Write-Host "构建成功: $exePath ($sizeMB MB)" -ForegroundColor Green
    if ($Installer) {
        Write-Host "安装包输出目录: $outDir" -ForegroundColor Green
    }
}
finally {
    Pop-Location
}
