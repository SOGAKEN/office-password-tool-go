@echo off
REM Windows用ビルドスクリプト

echo Office Password Tool - Go Build for Windows
echo.

where go >nul 2>&1
if %errorlevel% neq 0 (
    echo ERROR: Go is not installed or not in PATH
    echo Please install Go from https://go.dev/dl/
    pause
    exit /b 1
)

echo Go version:
go version
echo.

echo Downloading dependencies...
go mod download
if %errorlevel% neq 0 (
    echo ERROR: Failed to download dependencies
    pause
    exit /b 1
)

echo Building executable...
set CGO_ENABLED=1
set GOOS=windows
set GOARCH=amd64

go build -ldflags="-w -s" -o office-password-tool.exe ./cmd/office-password-tool
if %errorlevel% neq 0 (
    echo ERROR: Build failed
    pause
    exit /b 1
)

echo.
echo Build successful!
echo.

set DIST_NAME=OfficePasswordTool-Go
if exist %DIST_NAME% rmdir /s /q %DIST_NAME%
mkdir %DIST_NAME%
mkdir %DIST_NAME%\Target

copy office-password-tool.exe %DIST_NAME%\
copy config.yaml %DIST_NAME%\

echo Creating ZIP archive...
powershell -Command "Compress-Archive -Path '%DIST_NAME%' -DestinationPath '%DIST_NAME%.zip' -Force"

if exist %DIST_NAME%.zip (
    echo.
    echo Package created: %DIST_NAME%.zip
) else (
    echo.
    echo Failed to create ZIP. Files are in %DIST_NAME% folder
)

echo.
pause
