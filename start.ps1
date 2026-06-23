<#
.SYNOPSIS
    BBrand Project Startup Script
    Automatically initializes database and starts backend/frontend services
#>

# MySQL Configuration
$mysqlPath = "C:\Program Files\MySQL\MySQL Server 8.4\bin\mysql.exe"
$mysqlUser = "root"
$mysqlPassword = "fkd980224"
$databaseName = "bbrand"

# Project Paths
$projectRoot = $PWD.Path
$backendDir = Join-Path $projectRoot "backend"
$frontendDir = Join-Path $projectRoot "frontend"
$sqlFile = Join-Path $backendDir "sql\init.sql"

Write-Host "==========================================" -ForegroundColor Cyan
Write-Host "          BBrand Startup Script" -ForegroundColor Cyan
Write-Host "==========================================" -ForegroundColor Cyan
Write-Host ""

# Check MySQL Installation
if (-not (Test-Path $mysqlPath)) {
    Write-Host "ERROR: MySQL not found. Please check installation path." -ForegroundColor Red
    Write-Host "Expected path: $mysqlPath" -ForegroundColor Yellow
    Write-Host "Please modify mysqlPath variable in the script." -ForegroundColor Yellow
    exit 1
}

Write-Host "OK: MySQL path verified" -ForegroundColor Green

# Stop processes using required ports
Write-Host ""
Write-Host "Checking and stopping processes using ports..." -ForegroundColor Cyan
$ports = @(32767, 5173, 5174, 5175, 5176)
foreach ($port in $ports) {
    $process = Get-NetTCPConnection -LocalPort $port -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($process) {
        Write-Host "Port $port is in use by process $($process.OwningProcess), stopping..." -ForegroundColor Yellow
        try {
            Stop-Process -Id $process.OwningProcess -Force -ErrorAction Stop
            Write-Host "OK: Process stopped" -ForegroundColor Green
        }
        catch {
            Write-Host "ERROR: Failed to stop process: $_" -ForegroundColor Red
        }
    }
}

# Initialize Database
Write-Host ""
Write-Host "Initializing database..." -ForegroundColor Cyan

try {
    # Create database
    Write-Host "Creating database $databaseName..." -ForegroundColor Yellow
    $createDbCmd = "& `"$mysqlPath`" -u $mysqlUser -p$mysqlPassword -e `"CREATE DATABASE IF NOT EXISTS $databaseName DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;`""
    Invoke-Expression $createDbCmd

    # Import SQL file
    Write-Host "Importing initial data..." -ForegroundColor Yellow
    $sqlContent = Get-Content -Path $sqlFile -Raw
    $importCmd = "& `"$mysqlPath`" -u $mysqlUser -p$mysqlPassword $databaseName -e `"$sqlContent`""
    Invoke-Expression $importCmd

    Write-Host "OK: Database initialized successfully" -ForegroundColor Green
}
catch {
    Write-Host "ERROR: Database initialization failed: $_" -ForegroundColor Red
    exit 1
}

# Update configuration file
Write-Host ""
Write-Host "Updating configuration file..." -ForegroundColor Cyan
$configPath = Join-Path $backendDir "config\config.yaml"
if (Test-Path $configPath) {
    $configContent = Get-Content -Path $configPath -Raw
    $configContent = $configContent -replace 'mysql:root:[^@]+@tcp\(127\.0\.0\.1:3306\)/[^?]+', "mysql:root:$mysqlPassword@tcp(127.0.0.1:3306)/$databaseName"
    Set-Content -Path $configPath -Value $configContent -NoNewline
    Write-Host "OK: Configuration updated successfully" -ForegroundColor Green
}
else {
    Write-Host "ERROR: Configuration file not found: $configPath" -ForegroundColor Red
    exit 1
}

# Start backend service
Write-Host ""
Write-Host "Starting backend service..." -ForegroundColor Cyan
$backendProcess = Start-Process -FilePath "cmd.exe" -ArgumentList "/c", "go run main.go" -WorkingDirectory $backendDir -NoNewWindow -PassThru
Write-Host "OK: Backend service started (PID: $($backendProcess.Id))" -ForegroundColor Green
Write-Host "Service address: http://localhost:32767" -ForegroundColor Yellow

# Wait for backend to start
Write-Host ""
Write-Host "Waiting for backend to start..." -ForegroundColor Cyan
Start-Sleep -Seconds 3

# Start frontend admin
Write-Host ""
Write-Host "Starting frontend admin..." -ForegroundColor Cyan
$adminProcess = Start-Process -FilePath "cmd.exe" -ArgumentList "/c", "pnpm run dev:admin" -WorkingDirectory $frontendDir -NoNewWindow -PassThru
Write-Host "OK: Frontend admin started (PID: $($adminProcess.Id))" -ForegroundColor Green
Write-Host "Service address: http://localhost:5173" -ForegroundColor Yellow

# Start frontend user-pc
Write-Host ""
Write-Host "Starting frontend user-pc..." -ForegroundColor Cyan
$userPcProcess = Start-Process -FilePath "cmd.exe" -ArgumentList "/c", "pnpm run dev:user-pc" -WorkingDirectory $frontendDir -NoNewWindow -PassThru
Write-Host "OK: Frontend user-pc started (PID: $($userPcProcess.Id))" -ForegroundColor Green
Write-Host "Service address: http://localhost:5174" -ForegroundColor Yellow

# Start frontend user-h5
Write-Host ""
Write-Host "Starting frontend user-h5..." -ForegroundColor Cyan
$userH5Process = Start-Process -FilePath "cmd.exe" -ArgumentList "/c", "pnpm run dev:user-h5" -WorkingDirectory $frontendDir -NoNewWindow -PassThru
Write-Host "OK: Frontend user-h5 started (PID: $($userH5Process.Id))" -ForegroundColor Green
Write-Host "Service address: http://localhost:5175" -ForegroundColor Yellow

# Start frontend dealer
Write-Host ""
Write-Host "Starting frontend dealer..." -ForegroundColor Cyan
$dealerProcess = Start-Process -FilePath "cmd.exe" -ArgumentList "/c", "pnpm run dev:dealer" -WorkingDirectory $frontendDir -NoNewWindow -PassThru
Write-Host "OK: Frontend dealer started (PID: $($dealerProcess.Id))" -ForegroundColor Green
Write-Host "Service address: http://localhost:5176" -ForegroundColor Yellow

Write-Host ""
Write-Host "==========================================" -ForegroundColor Cyan
Write-Host "          Services started successfully!" -ForegroundColor Cyan
Write-Host "==========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Access addresses:" -ForegroundColor Yellow
Write-Host "Backend API: http://localhost:32767" -ForegroundColor White
Write-Host "Admin Panel: http://localhost:5173" -ForegroundColor White
Write-Host "User PC: http://localhost:5174" -ForegroundColor White
Write-Host "User H5: http://localhost:5175" -ForegroundColor White
Write-Host "Dealer Panel: http://localhost:5176" -ForegroundColor White
Write-Host ""
Write-Host "Default credentials: admin / admin" -ForegroundColor Yellow
Write-Host ""
Write-Host "Press Ctrl+C to stop all services" -ForegroundColor Gray

# Keep script running
while ($true) {
    Start-Sleep -Seconds 1
}
