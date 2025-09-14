while ($true) {
    $body = @{
        event = "trash_detected"
        location = "Laptop Simulation"
    } | ConvertTo-Json

    try {
        $response = Invoke-RestMethod -Uri "http://10.120.227.208:8080/event" `
            -Method Post `
            -ContentType "application/json" `
            -Body $body

        Write-Host "Response: $($response | ConvertTo-Json -Compress)" -ForegroundColor Green
    }
    catch {
        Write-Host "Error sending request: $_" -ForegroundColor Red
    }

    Start-Sleep -Seconds 5
}
