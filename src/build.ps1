<#
.SYNOPSIS
    AntigravityCN MyGo 原生界面构建脚本
.DESCRIPTION
    编译生成 Windows 单文件可执行程序 (AntigravityCN.exe) 与 NSIS 安装包。
#>

[CmdletBinding()]
param(
    [switch]$NoPause,
    [switch]$SkipInstaller,
    [switch]$CopyToRoot
)

# 确保控制台输出使用 UTF-8 编码
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$OutputEncoding = [System.Text.Encoding]::UTF8

$ErrorActionPreference = "Stop"

# 始终以脚本所在的 src 目录为工作目录，支持从仓库根目录直接调用
Set-Location -LiteralPath $PSScriptRoot

function Pause-Exit {
    param([int]$ExitCode = 0)
    if (-not $NoPause) {
        Write-Host ""
        Write-Host "按 Enter 键退出..." -ForegroundColor Gray
        try {
            [void][System.Console]::ReadLine()
        } catch {
            Read-Host
        }
    }
    exit $ExitCode
}

try {
    Write-Host ""
    Write-Host "================================================" -ForegroundColor Cyan
    Write-Host "   正在构建 AntigravityCN (MyGo 原生界面)" -ForegroundColor Cyan
    Write-Host "================================================" -ForegroundColor Cyan
    Write-Host ""

    # 1. 检查 Go 编译环境
    $goCmd = Get-Command go -ErrorAction SilentlyContinue
    if (-not $goCmd) {
        Write-Host "[错误] 未检测到 Go 编译环境，请先安装 Go 1.27.3+:" -ForegroundColor Red
        Write-Host "       下载地址: https://go.dev/dl/" -ForegroundColor Yellow
        Pause-Exit 1
    }
    $goVer = go version
    Write-Host "[OK] Go 编译环境: $goVer" -ForegroundColor Green

    # 2. 检查应用图标资源
    $iconFile = "resources\icon.png"
    if (-not (Test-Path $iconFile)) {
        Write-Host "[错误] 未找到应用图标: $iconFile" -ForegroundColor Red
        Pause-Exit 1
    }

    # 3. 检查是否有运行中的 AntigravityCN 占用目标文件
    $runningProc = Get-Process -Name "AntigravityCN" -ErrorAction SilentlyContinue
    if ($runningProc) {
        Write-Host "[*] 检测到 AntigravityCN 正在运行，正在关闭旧进程以释放文件占用..." -ForegroundColor Yellow
        Stop-Process -Name "AntigravityCN" -Force -ErrorAction SilentlyContinue
        Start-Sleep -Milliseconds 600
        Write-Host "[OK] 已关闭运行中的进程。" -ForegroundColor Green
    }

    # 4. 检查并构建模块化 preload.js 注入脚本
    $preloadBuildScript = "scripts\build_preload.js"
    if (Test-Path $preloadBuildScript) {
        $nodeCmd = Get-Command node -ErrorAction SilentlyContinue
        if ($nodeCmd) {
            Write-Host "[*] 正在从 patches/src/preload/ 组装最新 preload.js 补丁..." -ForegroundColor Yellow
            try {
                & node scripts/build_preload.js
                Write-Host "[OK] preload.js 组装完成。" -ForegroundColor Green
            } catch {
                Write-Host "[!] preload.js 组装异常，将使用现有文件继续构建。" -ForegroundColor DarkYellow
            }
        }
    }

    # 5. 执行 MyGo 构建
    Write-Host "[*] 正在执行 MyGo 构建打包..." -ForegroundColor Yellow
    $buildArgs = @("tool", "mygo", "build")
    if ($SkipInstaller) {
        $buildArgs += "-skip-installer"
    }
    & go @buildArgs
    if ($LASTEXITCODE -ne 0) {
        Write-Host "[错误] MyGo 编译失败，退出代码: $LASTEXITCODE" -ForegroundColor Red
        Pause-Exit $LASTEXITCODE
    }

    $outDir = "out\windows-amd64"
    $binPath = Join-Path $outDir "AntigravityCN.exe"
    if (Test-Path $binPath) {
        $fileSize = (Get-Item $binPath).Length / 1MB
        Write-Host ""
        Write-Host "[OK] 编译成功！" -ForegroundColor Green
        Write-Host ("     输出位置: {0}\{1}" -f (Get-Location), $binPath) -ForegroundColor Green
        Write-Host ("     文件大小: {0:N2} MB" -f $fileSize) -ForegroundColor Green

        if (-not $SkipInstaller) {
            $installerPath = Join-Path $outDir "antigravitycn-setup-4.0.0-amd64.exe"
            if (Test-Path $installerPath) {
                $installerSize = (Get-Item $installerPath).Length / 1MB
                Write-Host ("     安装包:   {0} ({1:N2} MB)" -f $installerPath, $installerSize) -ForegroundColor Green
            }
        }

        if ($CopyToRoot) {
            Copy-Item $binPath "AntigravityCN.exe" -Force
            Write-Host "     已同步输出至 src 目录: AntigravityCN.exe" -ForegroundColor Green
        }

        Write-Host ""
        Write-Host "================================================" -ForegroundColor Cyan
        Write-Host ("   您可以直接双击 {0} 运行！" -f $binPath) -ForegroundColor Cyan
        Write-Host "================================================" -ForegroundColor Cyan
    } else {
        Write-Host ("[错误] 未能找到编译输出文件: {0}" -f $binPath) -ForegroundColor Red
        Pause-Exit 1
    }

    Pause-Exit 0
}
catch {
    Write-Host ""
    Write-Host "[异常] 构建过程中发生错误:" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
    Pause-Exit 1
}
