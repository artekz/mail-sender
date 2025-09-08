@echo off
echo Starting Email Sender Application...
echo.

REM Check if config.json exists
if not exist "config.json" (
    echo ERROR: config.json not found!
    echo Please copy config.template.json to config.json and update it with your settings.
    echo.
    pause
    exit /b 1
)

REM Check for command line arguments
if "%1"=="list" (
    echo Listing available emails...
    go run main.go -list
) else if "%1"=="email" (
    if "%2"=="" (
        echo ERROR: Please specify email number. Usage: run.bat email 1 [month]
        pause
        exit /b 1
    )
    if "%3"=="" (
        echo Sending email #%2...
        go run main.go -email=%2
    ) else (
        echo Sending email #%2 with month=%3...
        go run main.go -email=%2 -month=%3
    )
) else if "%1"=="all" (
    if "%2"=="" (
        echo Sending all emails...
        go run main.go
    ) else (
        echo Sending all emails with month=%2...
        go run main.go -month=%2
    )
) else if "%1"=="help" (
    go run main.go -help
) else if "%1"=="" (
    echo Choose an option:
    echo [1] List available emails
    echo [2] Send specific email
    echo [3] Send all emails
    echo.
    set /p choice="Enter your choice (1-3): "
    
    if "!choice!"=="1" (
        echo.
        go run main.go -list
    ) else if "!choice!"=="2" (
        echo.
        go run main.go -list
        echo.
        set /p emailnum="Enter email number to send: "
        set /p monthval="Enter month value (or press Enter to skip): "
        if "!monthval!"=="" (
            go run main.go -email=!emailnum!
        ) else (
            go run main.go -email=!emailnum! -month=!monthval!
        )
    ) else if "!choice!"=="3" (
        echo.
        set /p monthval="Enter month value (or press Enter to skip): "
        if "!monthval!"=="" (
            go run main.go
        ) else (
            go run main.go -month=!monthval!
        )
    ) else (
        echo Invalid choice.
    )
) else (
    echo Usage:
    echo   run.bat                    - Interactive menu
    echo   run.bat list               - List available emails
    echo   run.bat email 1            - Send email #1
    echo   run.bat email 1 September  - Send email #1 with month=September
    echo   run.bat all                - Send all emails
    echo   run.bat all September      - Send all emails with month=September
    echo   run.bat help               - Show help information
)

echo.
echo Email operation completed.
pause
