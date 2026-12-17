@echo off
setlocal EnableExtensions EnableDelayedExpansion

rem ============================================================
rem  HRIS v2 - STOP
rem  Menghentikan server yang dijalankan oleh start.bat.
rem  Bila tidak ada PID file, dicari proses yang memakai APP_PORT.
rem ============================================================

set "ROOT=%~dp0"
set "API_DIR=%ROOT%api"
set "TMP_DIR=%ROOT%tmp"
set "PID_FILE=%TMP_DIR%\server.pid"

set "PORT=8091"
if exist "%API_DIR%\.env" (
    for /f "usebackq tokens=1,* delims==" %%A in ("%API_DIR%\.env") do (
        if /i "%%A"=="APP_PORT" set "PORT=%%B"
    )
    for /f "tokens=* delims= " %%A in ("!PORT!") do set "PORT=%%A"
)

set "DONE="

if exist "%PID_FILE%" (
    set "PID="
    for /f "usebackq delims=" %%P in ("%PID_FILE%") do if not defined PID set "PID=%%P"
    if defined PID (
        tasklist /FI "PID eq !PID!" 2>nul | "%SystemRoot%\System32\find.exe" /i "!PID!" >nul
        if not errorlevel 1 (
            taskkill /PID !PID! /T /F >nul 2>&1
            if errorlevel 1 (
                echo [X] Gagal menghentikan PID !PID!
                echo     Coba jalankan Command Prompt sebagai Administrator.
                exit /b 1
            )
            echo [OK] Server dihentikan dengan PID !PID!.
            set "DONE=1"
        ) else (
            echo [WARN] PID !PID! sudah tidak berjalan - PID file dibersihkan.
        )
    )
    del /q "%PID_FILE%" >nul 2>&1
)

if defined DONE (
    powershell -NoProfile -Command "Start-Sleep -Milliseconds 800" >nul
    exit /b 0
)

rem --- fallback: cari proses yang mendengarkan port aplikasi ---
set "PORT_PID="
for /f "usebackq delims=" %%P in (`powershell -NoProfile -Command "$c = @(Get-NetTCPConnection -LocalPort !PORT! -State Listen -ErrorAction SilentlyContinue); if ($c.Count -gt 0) { $c[0].OwningProcess }"`) do set "PORT_PID=%%P"

if not defined PORT_PID (
    echo [WARN] Server tidak sedang berjalan.
    exit /b 0
)

echo [*] Menghentikan proses PID !PORT_PID! yang memakai port !PORT!...
taskkill /PID !PORT_PID! /T /F >nul 2>&1
if errorlevel 1 (
    echo [X] Gagal menghentikan PID !PORT_PID!.
    echo     Coba jalankan Command Prompt sebagai Administrator.
    exit /b 1
)
echo [OK] Proses PID !PORT_PID! dihentikan.
exit /b 0
