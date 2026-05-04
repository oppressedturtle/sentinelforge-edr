[CmdletBinding(SupportsShouldProcess = $true)]
param(
  [string]$InstallDir = "C:\ProgramData\SentinelForge",
  [string]$ServiceName = "SentinelForgeAgent",
  [switch]$PurgeData
)

$ErrorActionPreference = "Stop"

function Assert-Admin {
  $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
  $principal = New-Object Security.Principal.WindowsPrincipal($identity)
  if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    throw "Run this uninstaller from an elevated PowerShell session."
  }
}

Assert-Admin

$service = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
if ($service) {
  if ($service.Status -ne "Stopped") {
    Stop-Service -Name $ServiceName -Force -ErrorAction SilentlyContinue
  }
  & sc.exe delete $ServiceName | Out-Null
  Write-Host "Deleted service $ServiceName."
} else {
  Write-Host "Service $ServiceName is not installed."
}

if ($PurgeData) {
  Remove-Item -Recurse -Force -Path $InstallDir -ErrorAction SilentlyContinue
  Write-Host "Removed $InstallDir."
} else {
  Write-Host "Preserved $InstallDir. Use -PurgeData to remove logs, config, and quarantine files."
}
