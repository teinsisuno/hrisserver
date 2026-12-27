@echo off
setlocal EnableExtensions EnableDelayedExpansion

rem ============================================================
rem  HRIS v2 - DEV
rem  Menjalankan mode pengembangan tanpa build exe:
rem    - backend : go run ./cmd/hris server  (jendela terpisah)
rem    - frontend: npm run dev               (jendela ini, http://127.0.0.1:5173)
rem  Prasyarat: Go, Node.js/npm, dan api\.env sudah ada.
rem  Catatan: variabel folder frontend sengaja bernama WEB_APP_DIR, bukan WEB_DIR,
rem  karena WEB_DIR adalah env aplikasi (web\dist) yang tidak boleh tertimpa.
rem  Hentikan : Ctrl+C di jendela ini, lalu tutup jendela HRIS API.
rem ============================================================

set "ROOT=%~dp0"
set "API_DIR=%ROOT%api"
set "WEB_APP_DIR=%ROOT%web"

where go >nul 2>&1
if errorlevel 1 (
    echo [X] go tidak ditemukan di PATH. Pastikan Go sudah terpasang.
    exit /b 1
)
where npm >nul 2>&1
if errorlevel 1 (
    echo [X] npm tidak ditemukan di PATH. Pastikan Node.js sudah terpasang.
    exit /b 1
)
if not exist "%API_DIR%\go.mod" (
    echo [X] go.mod tidak ditemukan di %API_DIR%
    exit /b 1
)
if not exist "%API_DIR%\.env" (
    echo [X] File .env belum ada: %API_DIR%\.env
    echo     Salin api\.env.example menjadi api\.env lalu sesuaikan nilainya.
    exit /b 1
)
if not exist "%WEB_APP_DIR%\package.json" (
    echo [X] package.json tidak ditemukan di %WEB_APP_DIR%
    exit /b 1
)

rem --- backend: go run di jendela terpisah ---
echo [*] Menjalankan backend: go run ./cmd/hris server
start "HRIS API (go run)" /D "%API_DIR%" cmd /k go run ./cmd/hris server

rem --- frontend: Vite di jendela ini ---
pushd "%WEB_APP_DIR%"
if not exist "node_modules" (
    if exist "package-lock.json" (
        echo [*] npm ci...
        call npm ci
    ) else (
        echo [*] npm install...
        call npm install
    )
    if errorlevel 1 (
        popd
        echo [X] Gagal memasang dependency frontend.
        exit /b 1
    )
)
echo [*] Menjalankan frontend: npm run dev - http://127.0.0.1:5173
call npm run dev
set "RC=%ERRORLEVEL%"
popd
exit /b %RC%
