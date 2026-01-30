# Stop server running on port 8080
$port = 8080

try {
    $pids = Get-NetTCPConnection -LocalPort $port -State Listen,Established |
        Select-Object -ExpandProperty OwningProcess -Unique
} catch {
    $pids = @()
}

if (-not $pids -or $pids.Count -eq 0) {
    Write-Host "No server process found on port $port." -ForegroundColor Yellow
    exit 0
}

Write-Host "Stopping server process(es) on port ${port}: $($pids -join ', ')" -ForegroundColor Cyan
Stop-Process -Id $pids -Force
Write-Host "Server stopped." -ForegroundColor Green
