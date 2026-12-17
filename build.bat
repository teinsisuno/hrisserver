@echo off
setlocal EnableExtensions

rem ============================================================
rem  HRIS v2 - BUILD SEMUA
rem  1. frontend : npm run build  -> web\dist
rem  2. backend  : go build       -> api\server.exe
rem ============================================================

call "%~dp0build-web.bat"
if errorlevel 1 (
    echo [X] Build dihentikan: frontend gagal.
    exit /b 1
)

call "%~dp0build-go.bat"
if errorlevel 1 (
    echo [X] Build dihentikan: backend gagal.
    exit /b 1
)

echo.
echo [OK] Semua build selesai. Jalankan start.bat.
exit /b 0
