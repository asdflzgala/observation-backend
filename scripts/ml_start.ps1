<#
Setup and start ML service (PowerShell).
Usage:
  .\ml_start.ps1            # setup venv, install deps, generate proto, start server (no training)
  .\ml_start.ps1 -Train     # also run training before starting server

This script will:
 - create and activate .venv if not present
 - install Python deps from ml_service/requirements.txt
 - generate Python gRPC code into ml_service/proto
 - optionally run training (creates ml_service/models)
 - start ml_service/grpc_server.py in a new PowerShell window
#>

[CmdletBinding()]
param(
    [switch]$Train
)

Write-Host "Running ml_start.ps1 (Train=$Train)"

# allow running activation script for this session
Set-ExecutionPolicy -Scope Process -ExecutionPolicy Bypass -ErrorAction SilentlyContinue

if (-not (Test-Path -Path ".venv")) {
    Write-Host "Creating virtualenv .venv..."
    python -m venv .venv
}

Write-Host "Activating virtualenv..."
. .\.venv\Scripts\Activate.ps1

Write-Host "Upgrading pip and installing requirements..."
python -m pip install --upgrade pip setuptools wheel
pip install -r ml_service/requirements.txt

Write-Host "Generating Python gRPC code into ml_service/proto (if missing)..."
python -m grpc_tools.protoc -I. --python_out=ml_service/proto --grpc_python_out=ml_service/proto handler/proto/weather.proto

if ($Train) {
    Write-Host "Training models (this may take some minutes)..."
    python ml_service/train.py --data ml_service/data/weatherAUS.csv --out ml_service/models
}

# Start gRPC server in a new PowerShell window so this script can exit while server runs
$serverCmd = 'python ml_service/grpc_server.py --host 0.0.0.0 --port 50051 --models ml_service/models'
Write-Host "Starting ML gRPC server: $serverCmd"
Start-Process powershell -ArgumentList "-NoExit","-Command",$serverCmd -WindowStyle Normal

Write-Host "ML service should be starting in a new window. Use ml_e2e_test.ps1 to run tests."
