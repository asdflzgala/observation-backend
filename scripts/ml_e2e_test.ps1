<#
Simple end-to-end test script for ML service (gRPC).
Requirements: ML gRPC server is running (localhost:50051) and models exist in ml_service/models

Usage:
  .\ml_e2e_test.ps1
#>

Write-Host "Running ML E2E test..."

if (-not (Test-Path 'ml_service/models')) {
    Write-Host "Warning: ml_service/models not found. Run training first or use -Train in ml_start.ps1"
}

Write-Host "Activating virtualenv if present..."
if (Test-Path '.venv\Scripts\Activate.ps1') {
    Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass -ErrorAction SilentlyContinue
    . .\.venv\Scripts\Activate.ps1
}

Write-Host "Running test_grpc.py..."
python ml_service/test_grpc.py

Write-Host "E2E test finished. If predictions printed, ML service is responding." 
