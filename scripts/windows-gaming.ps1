param(
    [Parameter(Mandatory=$true)][string]$GatewayUrl,
    [Parameter(Mandatory=$true)][string]$SecretFile,
    [string]$ArchBootId = ''
)

if ($ArchBootId -match '^\{[0-9a-fA-F-]{36}\}$') {
    Add-Type -Namespace WakeClub -Name Clock -MemberDefinition '[System.Runtime.InteropServices.DllImport("kernel32.dll")] public static extern ulong GetTickCount64();'
    for ($attempt = 0; $attempt -lt 12; $attempt++) {
        try {
            $Secret = (Get-Content -LiteralPath $SecretFile -Raw).Trim()
            $body = @{ boot_age_seconds = ([WakeClub.Clock]::GetTickCount64() / 1000.0) } | ConvertTo-Json -Compress
            $intent = Invoke-RestMethod -Uri "$GatewayUrl/internal/wake-intent" -Method Post -Headers @{ 'X-Gateway-Secret' = $Secret } -ContentType 'application/json' -Body $body -TimeoutSec 5
            if ($intent.boot_arch) {
                & bcdedit.exe /set '{fwbootmgr}' bootsequence $ArchBootId | Out-Null
                if ($LASTEXITCODE -eq 0) {
                    & shutdown.exe /r /t 0
                    exit
                }
            }
            break
        } catch {
            Start-Sleep -Seconds 5
        }
    }
}

while ($true) {
    try {
        $Secret = (Get-Content -LiteralPath $SecretFile -Raw).Trim()
        Invoke-RestMethod -Uri "$GatewayUrl/internal/state" -Method Post -Headers @{ 'X-Gateway-Secret' = $Secret } -ContentType 'application/json' -Body '{"state":"gaming"}' -TimeoutSec 5 | Out-Null
    } catch {
    }
    Start-Sleep -Seconds 5
}
