@echo off
REM Demo script for the Extended gRPC Caching Proxy Service
REM This script demonstrates the complete system with Redis and Control Plane

echo 🚀 Extended gRPC Caching Proxy Service Demo
echo ==============================================
echo.

echo [INFO] Starting demo...
echo.

REM Check if Go is installed
where go >nul 2>&1
if %errorlevel% neq 0 (
    echo [ERROR] Go is not installed. Please install Go 1.21+
    pause
    exit /b 1
)

REM Check if Python is installed
where python >nul 2>&1
if %errorlevel% neq 0 (
    echo [ERROR] Python is not installed. Please install Python 3.8+
    pause
    exit /b 1
)

REM Install dependencies
echo [INFO] Installing dependencies...
make deps
if %errorlevel% neq 0 (
    echo [ERROR] Failed to install Go dependencies
    pause
    exit /b 1
)

make control-plane-install
if %errorlevel% neq 0 (
    echo [ERROR] Failed to install Python dependencies
    pause
    exit /b 1
)

make install-protoc
if %errorlevel% neq 0 (
    echo [ERROR] Failed to install protobuf plugins
    pause
    exit /b 1
)

REM Build the project
echo [INFO] Building the project...
make build
if %errorlevel% neq 0 (
    echo [ERROR] Failed to build project
    pause
    exit /b 1
)

echo [SUCCESS] Project built successfully
echo.

REM Start Control Plane
echo [INFO] Starting Control Plane service...
cd control_plane
start "Control Plane" python -m uvicorn main:app --host 0.0.0.0 --port 8000 --reload
cd ..

REM Wait for control plane to start
echo [INFO] Waiting for Control Plane to start...
timeout /t 10 /nobreak >nul

REM Create sample cache rules
echo [INFO] Creating sample cache rules...
curl -s -X POST "http://localhost:8000/rules" -H "Content-Type: application/json" -d "{\"url_pattern\": \"/api/users.*\", \"ttl\": 300, \"method\": \"GET\"}" >nul
curl -s -X POST "http://localhost:8000/rules" -H "Content-Type: application/json" -d "{\"url_pattern\": \"/api/products.*\", \"ttl\": 600, \"method\": \"GET\"}" >nul
curl -s -X POST "http://localhost:8000/rules" -H "Content-Type: application/json" -d "{\"url_pattern\": \"/api/data.*\", \"ttl\": 120, \"method\": \"*\"}" >nul

echo [SUCCESS] Sample cache rules created
echo.

REM Start Go Service
echo [INFO] Starting Go gRPC service...
start "Go Service" bin\server.exe -control-url http://localhost:8000

REM Wait for service to start
echo [INFO] Waiting for Go service to start...
timeout /t 5 /nobreak >nul

echo [SUCCESS] Go service started
echo.

REM Show system status
echo 📊 System Status
echo ================
echo Control Plane: RUNNING (http://localhost:8000)
echo   - API Docs: http://localhost:8000/docs
echo   - Health: http://localhost:8000/health
echo Go Service: RUNNING (localhost:50051)
echo.

echo Cache Rules:
curl -s "http://localhost:8000/rules" | python -c "import json, sys; rules = json.load(sys.stdin); [print(f'  - {rule[\"url_pattern\"]} (TTL: {rule[\"ttl\"]}s, Method: {rule[\"method\"]})') for rule in rules]"
echo.

echo [SUCCESS] Demo completed successfully!
echo.
echo The system is now running. You can:
echo   - View API docs: http://localhost:8000/docs
echo   - Check cache rules: curl http://localhost:8000/rules
echo   - Test the proxy: bin\client.exe
echo.
echo Press any key to stop all services...
pause >nul

REM Cleanup
echo [INFO] Cleaning up...
taskkill /f /im python.exe >nul 2>&1
taskkill /f /im server.exe >nul 2>&1

echo [SUCCESS] Cleanup completed
pause
