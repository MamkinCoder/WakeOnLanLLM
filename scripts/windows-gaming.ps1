param(
    [Parameter(Mandatory=$true)][string]$GatewayUrl,
    [Parameter(Mandatory=$true)][string]$Secret
)

while ($true) {
    try {
        Invoke-RestMethod -Uri "$GatewayUrl/internal/state" -Method Post -Headers @{ 'X-Gateway-Secret' = $Secret } -ContentType 'application/json' -Body '{"state":"gaming"}' -TimeoutSec 5 | Out-Null
    } catch {
    }
    Start-Sleep -Seconds 30
}
