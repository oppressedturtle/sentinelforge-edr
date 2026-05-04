[CmdletBinding(SupportsShouldProcess = $true)]
param(
  [string]$ServerUrl,
  [string]$TenantId,
  [string]$EnrollmentToken,
  [string]$InstallDir = "C:\ProgramData\SentinelForge",
  [string]$ServiceName = "SentinelForgeAgent",
  [string]$BinaryPath = ".\sentinelforge-agent.exe",
  [ValidateSet("LocalService", "LocalSystem")]
  [string]$ServiceAccount = "LocalService",
  [switch]$Force
)

$ErrorActionPreference = "Stop"

function Assert-Admin {
  $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
  $principal = New-Object Security.Principal.WindowsPrincipal($identity)
  if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    throw "Run this installer from an elevated PowerShell session."
  }
}

function Set-JsonProperty {
  param(
    [Parameter(Mandatory = $true)] [pscustomobject]$Object,
    [Parameter(Mandatory = $true)] [string]$Name,
    [Parameter(Mandatory = $true)] $Value
  )
  if ($Object.PSObject.Properties.Name -contains $Name) {
    $Object.$Name = $Value
  } else {
    $Object | Add-Member -NotePropertyName $Name -NotePropertyValue $Value
  }
}

Assert-Admin

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$sourceBinary = Resolve-Path $BinaryPath
$targetBinary = Join-Path $InstallDir "sentinelforge-agent.exe"
$configPath = Join-Path $InstallDir "agent.json"
$logsDir = Join-Path $InstallDir "logs"
$quarantineDir = Join-Path $InstallDir "quarantine"
$exampleConfig = Join-Path $scriptDir "agent.example.json"

New-Item -ItemType Directory -Force -Path $InstallDir, $logsDir, $quarantineDir | Out-Null
Copy-Item -Force -Path $sourceBinary -Destination $targetBinary

if (-not (Test-Path $configPath)) {
  Copy-Item -Force -Path $exampleConfig -Destination $configPath
}

$config = Get-Content -Raw -Path $configPath | ConvertFrom-Json
if ($ServerUrl) { Set-JsonProperty -Object $config -Name "server_url" -Value $ServerUrl }
if ($TenantId) { Set-JsonProperty -Object $config -Name "tenant_id" -Value $TenantId }
if ($EnrollmentToken) { Set-JsonProperty -Object $config -Name "enrollment_token" -Value $EnrollmentToken }
if (-not $config.agent_id -or $config.agent_id -eq "auto-generated") {
  Set-JsonProperty -Object $config -Name "agent_id" -Value ([guid]::NewGuid().ToString())
}
if (-not ($config.PSObject.Properties.Name -contains "enable_real_isolation")) {
  Set-JsonProperty -Object $config -Name "enable_real_isolation" -Value $false
}
$config | ConvertTo-Json -Depth 10 | Set-Content -Encoding UTF8 -Path $configPath

if ($ServiceAccount -eq "LocalService") {
  & icacls $InstallDir /grant "NT AUTHORITY\LOCAL SERVICE:(OI)(CI)M" /T | Out-Null
  $serviceObj = "NT AUTHORITY\LocalService"
} else {
  $serviceObj = "LocalSystem"
}

$existing = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
if ($existing) {
  if (-not $Force) {
    throw "Service $ServiceName already exists. Re-run with -Force to replace it."
  }
  Stop-Service -Name $ServiceName -Force -ErrorAction SilentlyContinue
  & sc.exe delete $ServiceName | Out-Null
  Start-Sleep -Seconds 2
}

$binPath = "`"$targetBinary`" -config `"$configPath`""
& sc.exe create $ServiceName binPath= $binPath start= auto DisplayName= "SentinelForge EDR Agent" obj= $serviceObj | Out-Null
& sc.exe description $ServiceName "SentinelForge defensive endpoint telemetry agent" | Out-Null
& sc.exe failure $ServiceName reset= 60 actions= restart/60000/restart/60000/restart/120000 | Out-Null

Start-Service -Name $ServiceName
Write-Host "SentinelForge agent installed and started."
Write-Host "Config: $configPath"
Write-Host "Logs:   $logsDir\agent.log"
