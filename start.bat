@echo off
setlocal EnableExtensions EnableDelayedExpansion

rem ============================================================
rem  HRIS v2 - START
rem  Menjalankan api\server.exe yang juga melayani web\dist
rem  dalam satu proses (mode produksi lokal).
rem  Untuk mode dev dua terminal, lihat README.
rem ============================================================

set "ROOT=%~dp0"
set "API_DIR=%ROOT%api"
set "WEB_DIST=%ROOT%web\dist"
set "TMP_DIR=%ROOT%tmp"
set "EXE=%API_DIR%\server.exe"
set "PID_FILE=%TMP_DIR%\server.pid"
set "LOG=%TMP_DIR%\server.log"
set "ERRLOG=%TMP_DIR%\server.err.log"

if not exist "%API_DIR%\.env" (
    echo [X] File .env tidak ditemukan: %API_DIR%\.env
    echo     Salin .env.example menjadi .env lalu sesuaikan nilainya.
    exit /b 1
)
if not exist "%EXE%" (
    echo [X] server.exe belum ada: %EXE%
    echo     Jalankan build.bat terlebih dahulu.
    exit /b 1
)
if not exist "%WEB_DIST%\index.html" (
    echo [X] Build frontend belum ada: %WEB_DIST%\index.html
    echo     Jalankan build.bat terlebih dahulu.
    exit /b 1
)
if not exist "%TMP_DIR%" mkdir "%TMP_DIR%"

rem --- port aplikasi dari .env, default 8091 ---
set "PORT=8091"
for /f "usebackq tokens=1,* delims==" %%A in ("%API_DIR%\.env") do (
    if /i "%%A"=="APP_PORT" set "PORT=%%B"
)
for /f "tokens=* delims= " %%A in ("!PORT!") do set "PORT=%%A"

rem --- sudah berjalan? ---
if exist "%PID_FILE%" (
    set "OLD_PID="
    for /f "usebackq delims=" %%P in ("%PID_FILE%") do if not defined OLD_PID set "OLD_PID=%%P"
    if defined OLD_PID (
        tasklist /FI "PID eq !OLD_PID!" 2>nul | "%SystemRoot%\System32\find.exe" /i "!OLD_PID!" >nul
        if not errorlevel 1 (
            echo [WARN] Server sudah berjalan dengan PID !OLD_PID!
            echo     URL: http://127.0.0.1:!PORT!
            exit /b 0
        )
    )
    del /q "%PID_FILE%" >nul 2>&1
)

echo [*] Menjalankan server...
powershell -NoProfile -ExecutionPolicy Bypass -Command "$p = Start-Process -FilePath '!EXE!' -WorkingDirectory '!API_DIR!' -RedirectStandardOutput '!LOG!' -RedirectStandardError '!ERRLOG!' -WindowStyle Hidden -PassThru; Set-Content -LiteralPath '!PID_FILE!' -Value $p.Id -Encoding ascii"
if errorlevel 1 (
    echo [X] Gagal menjalankan server.exe
    exit /b 1
)
if not exist "%PID_FILE%" (
    echo [X] Gagal menyimpan PID server
    exit /b 1
)

set "PID="
for /f "usebackq delims=" %%P in ("%PID_FILE%") do if not defined PID set "PID=%%P"
if not defined PID (
    echo [X] PID server tidak terbaca
    exit /b 1
)

rem --- beri waktu start, lalu pastikan proses masih hidup ---
powershell -NoProfile -Command "Start-Sleep -Milliseconds 2000" >nul
tasklist /FI "PID eq !PID!" 2>nul | "%SystemRoot%\System32\find.exe" /i "!PID!" >nul
if errorlevel 1 (
    echo [X] Server berhenti tepat setelah dijalankan.
    echo     ---- 20 baris terakhir server.err.log ----
    powershell -NoProfile -Command "Get-Content -LiteralPath '!ERRLOG!' -Tail 20 -ErrorAction SilentlyContinue"
    del /q "%PID_FILE%" >nul 2>&1
    exit /b 1
)

echo [OK] Server berjalan dengan PID !PID!
echo      URL      : http://127.0.0.1:!PORT!
echo      Stdout   : %LOG%
echo      Stderr   : %ERRLOG%
echo      Hentikan : stop.bat
exit /b 0
