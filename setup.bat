@echo off
echo =================================
echo Gmail Email Sender Setup
echo =================================
echo.

REM Check if config.json already exists
if exist "config.json" (
    echo config.json already exists.
    echo If you want to recreate it, delete the existing file first.
    echo.
    goto :menu
)

REM Copy template to config.json
echo Creating config.json from template...
copy "config.template.json" "config.json" >nul

if errorlevel 1 (
    echo ERROR: Failed to create config.json
    pause
    exit /b 1
)

echo ✅ config.json created successfully!
echo.
echo ⚠️  IMPORTANT: You need to edit config.json and update:
echo   1. Replace YOUR_EMAIL@gmail.com with your Gmail address
echo   2. Replace YOUR_APP_PASSWORD with your Gmail App Password
echo   3. Update recipient email addresses
echo.

:menu
echo What would you like to do?
echo [1] Edit config.json
echo [2] Run the email sender
echo [3] Build the application
echo [4] Exit
echo.
set /p choice="Enter your choice (1-4): "

if "%choice%"=="1" goto :edit_config
if "%choice%"=="2" goto :run_app
if "%choice%"=="3" goto :build_app
if "%choice%"=="4" goto :exit

echo Invalid choice. Please try again.
echo.
goto :menu

:edit_config
echo Opening config.json in notepad...
notepad config.json
goto :menu

:run_app
echo Running email sender...
echo.
go run main.go
echo.
pause
goto :menu

:build_app
echo Building application...
go build
if errorlevel 1 (
    echo Build failed!
) else (
    echo ✅ Build successful! Created mail-sender.exe
)
echo.
pause
goto :menu

:exit
echo Goodbye!
pause
