# Check if CGO_ENABLED is set
$env:CGO_ENABLED = "1"

Write-Host "Checking for dependencies..." -ForegroundColor Cyan
go mod tidy

Write-Host "Starting Real-Time Forum Server..." -ForegroundColor Green
Write-Host "Access the app at: http://localhost:8080" -ForegroundColor Yellow
go run .
