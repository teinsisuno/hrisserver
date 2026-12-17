@echo off
setlocal EnableExtensions EnableDelayedExpansion

rem ============================================================
rem  HRIS v2 - BUILD BACKEND
rem  go build -o server.exe ./cmd/server
rem  Hasil: api\server.exe
rem ============================================================

set "ROOT=%~dp0"
set "API_DIR=%ROOT%api"
set "PID_FILE=%ROOT%tmp\server.pid"

where go >nul 2>&1
if errorlevel 1 (
    echo [X] go tidak ditemukan di PATH. Pastikan Go sudah terpasang.
    exit /b 1
)
if not exist "%API_DIR%\go.mod" (
    echo [X] go.mod tidak ditemukan di %API_DIR%
    exit /b 1
)

rem --- server.exe yang sedang berjalan tidak bisa ditimpa di Windows ---
if exist "%PID_FILE%" (
    set "RUN_PID="
    for /f "usebackq delims=" %%P in ("%PID_FILE%") do if not defined RUN_PID set "RUN_PID=%%P"
    if defined RUN_PID (
        tasklist /FI "PID eq !RUN_PID!" 2>nul | "%SystemRoot%\System32\find.exe" /i "!RUN_PID!" >nul
        if not errorlevel 1 (
            echo [X] Server sedang berjalan dengan PID !RUN_PID!.
            echo     Hentikan dulu dengan stop.bat, lalu ulangi build.
            exit /b 1
        )
    )
)

pushd "%API_DIR%"
echo [*] go build -o server.exe ./cmd/server
go build -o server.exe ./cmd/server
if errorlevel 1 (
    popd
    echo [X] Build Go gagal.
    exit /b 1
)
popd

if not exist "%API_DIR%\server.exe" (
    echo [X] server.exe tidak terbentuk.
    exit /b 1
)
echo [OK] Backend dibangun: %API_DIR%\server.exe
exit /b 0
