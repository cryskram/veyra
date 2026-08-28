@echo off
rem render.cmd - build Veyra once, render a folder, verify byte-for-byte
rem determinism. Native Windows (cmd) equivalent of scripts/render.sh.
rem
rem Usage:  scripts\render.cmd <folder> [--seed N] [--size WxH] [--style NAME]
rem                             [--theme NAME] [--out DIR]
rem Omit --theme to render both built-in themes (tokyo-night, nord).
setlocal EnableExtensions EnableDelayedExpansion

set "SEED=42"
set "SIZE=1920x1080"
set "STYLE=constellation"
set "THEME="
set "OUTDIR="
set "FOLDER="

rem --- resolve repo root from this script's location (scripts\..) and cd there
set "ROOT=%~dp0.."
for %%R in ("%ROOT%") do set "ROOT=%%~fR"
cd /d "%ROOT%" || ( echo couldn't cd to %ROOT% & exit /b 1 )

rem --- parse arguments (flags can appear in any order)
:loop
if "%~1"=="" goto :goto_run
if /i "%~1"=="--seed"   ( set "SEED=%~2" & shift & shift & goto :loop )
if /i "%~1"=="--size"   ( set "SIZE=%~2" & shift & shift & goto :loop )
if /i "%~1"=="--style"  ( set "STYLE=%~2" & shift & shift & goto :loop )
if /i "%~1"=="--theme"  ( set "THEME=%~2" & shift & shift & goto :loop )
if /i "%~1"=="--out"    ( set "OUTDIR=%~2" & shift & shift & goto :loop )
set "FOLDER=%~1" & shift & goto :loop

:goto_run
if not defined FOLDER          goto :usage
if not exist "%FOLDER%"        ( echo not a directory: %FOLDER% & exit /b 1 )
if not defined OUTDIR set "OUTDIR=%ROOT%\.renders"
if not exist "%OUTDIR%" mkdir "%OUTDIR%" >nul

if defined THEME ( set "THEMES=%THEME%" ) else ( set "THEMES=tokyo-night nord" )

rem --- build once (cache the binary under TEMP)
set "BIN=%TEMP%\veyra-render\veyra.exe"
if not exist "%BIN%" (
  echo building veyra...
  if not exist "%TEMP%\veyra-render" mkdir "%TEMP%\veyra-render" >nul
  go build -o "%BIN%" ./cmd/veyra || ( echo build failed & exit /b 1 )
)

echo folder: %FOLDER%
echo config: style=%STYLE% size=%SIZE% seed=%SEED% themes=%THEMES%
echo.

for %%T in (%THEMES%) do (
  set "base=%OUTDIR%\%%~T-%STYLE%-%SIZE%-seed%SEED%"

  "%BIN%" "%FOLDER%" --seed %SEED% --size %SIZE% --style %STYLE% --theme %%~T --output "!base!.png" >nul
  if errorlevel 1 ( echo render FAILED for %%~T & exit /b 1 )
  echo rendered %%~T -^> "!base!.png"

  "%BIN%" "%FOLDER%" --seed %SEED% --size %SIZE% --style %STYLE% --theme %%~T --output "!base!.CHECK.png" >nul
  if errorlevel 1 ( echo determinism render FAILED for %%~T & del "!base!.CHECK.png" & exit /b 1 )
  fc /b "!base!.png" "!base!.CHECK.png" >nul
  if errorlevel 2 ( echo determinism check error for %%~T & del "!base!.CHECK.png" & exit /b 1 )
  if errorlevel 1 (
      echo  ^* determinism FAILED for %%~T
      del "!base!.CHECK.png"
      exit /b 1
  ) else (
      del "!base!.CHECK.png"
      echo  ^* determinism: byte-identical OK
  )
)

echo.
echo done. Open "!OUTDIR!" to inspect the rendered PNGs.
exit /b 0

:usage
echo usage: scripts\render.cmd ^<folder^> [--seed N] [--size WxH] [--style NAME] [--theme NAME] [--out DIR]
exit /b 1