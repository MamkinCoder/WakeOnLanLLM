param(
    [Parameter(Mandatory=$true)][string]$EthernetAlias,
    [string]$GatewayUrl = 'http://10.77.0.1',
    [string]$ArchBootId = ''
)

$ErrorActionPreference = 'Stop'
$adapter = Get-NetAdapter -Name $EthernetAlias
if ($adapter.HardwareInterface -ne $true) { throw 'Choose the physical Ethernet adapter.' }

$address = Get-NetIPAddress -InterfaceIndex $adapter.ifIndex -AddressFamily IPv4 -IPAddress '10.77.0.2' -ErrorAction SilentlyContinue
if (-not $address) {
    New-NetIPAddress -InterfaceIndex $adapter.ifIndex -IPAddress '10.77.0.2' -PrefixLength 24 | Out-Null
}

$directory = Join-Path $env:ProgramData 'WakeClub'
New-Item -ItemType Directory -Path $directory -Force | Out-Null
icacls.exe $directory /inheritance:r /grant:r '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-544:(OI)(CI)F' | Out-Null
if ($LASTEXITCODE -ne 0) { throw 'Could not restrict the secret directory.' }
$secretFile = Join-Path $directory 'state-secret.txt'
$scriptFile = Join-Path $directory 'windows-gaming.ps1'
$secret = Read-Host 'Enter STATE_SECRET from the Pi' -AsSecureString
$value = [System.Net.NetworkCredential]::new('', $secret).Password
if ($value.Length -lt 16) { throw 'STATE_SECRET must be at least 16 characters.' }
[System.IO.File]::WriteAllText($secretFile, $value)
Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'windows-gaming.ps1') -Destination $scriptFile -Force

$arguments = '-NoProfile -ExecutionPolicy Bypass -File "{0}" -GatewayUrl "{1}" -SecretFile "{2}"' -f $scriptFile, $GatewayUrl, $secretFile
if ($ArchBootId) { $arguments += ' -ArchBootId "{0}"' -f $ArchBootId }
$action = New-ScheduledTaskAction -Execute 'powershell.exe' -Argument $arguments
$trigger = New-ScheduledTaskTrigger -AtStartup
$principal = New-ScheduledTaskPrincipal -UserId 'SYSTEM' -LogonType ServiceAccount
$settings = New-ScheduledTaskSettingsSet -RestartCount 999 -RestartInterval (New-TimeSpan -Minutes 1) -ExecutionTimeLimit (New-TimeSpan -Seconds 0)
Register-ScheduledTask -TaskName 'WakeClubWindowsState' -Action $action -Trigger $trigger -Principal $principal -Settings $settings -Force | Out-Null
Start-ScheduledTask -TaskName 'WakeClubWindowsState'

Write-Host ('Ethernet MAC for PC_MAC: {0}' -f $adapter.MacAddress)
Write-Host 'Windows state heartbeat installed. Confirm Wake on Magic Packet and wake from shutdown in adapter firmware and BIOS.'
