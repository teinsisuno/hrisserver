@echo off
setlocal EnableExtensions

rem ============================================================
rem  HRIS v2 - BUILD FRONTEND
rem  npm ci / npm install bila perlu, lalu npm run build.
rem  Hasil: web\dist
rem ============================================================

set "ROOT=%~dp0"
set "WEB_DIR=%ROOT%web"

where npm >nul 2>&1
if errorlevel 1 (
    echo [X] npm tidak ditemukan di PATH. Pastikan Node.js sudah terpasang.
    exit /b 1
)
if not exist "%WEB_DIR%\package.json" (
    echo [X] package.json tidak ditemukan di %WEB_DIR%
    exit /b 1
)

pushd "%WEB_DIR%"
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

echo [*] npm run build...
call npm run build
if errorlevel 1 (
    popd
    echo [X] Build frontend gagal.
    exit /b 1
)
popd

if not exist "%WEB_DIR%\dist\index.html" (
    echo [X] Build selesai tetapi web\dist\index.html tidak ditemukan.
    exit /b 1
)
echo [OK] Frontend dibangun: %WEB_DIR%\dist
exit /b 0
