# Detection Rules

SentinelForge runs each ingested event through a small built-in rules engine. Rules are intentionally readable Python functions so portfolio reviewers can inspect and extend them quickly.

| Rule ID | Rule Name | Severity | MITRE ATT&CK | Summary |
|---|---|---:|---|---|
| SF-PS-001 | PowerShell Encoded Command | high | T1059.001 | Detects `-EncodedCommand` and related aliases. |
| SF-PS-002 | PowerShell Remote Download | high | T1105 | Detects PowerShell download indicators such as `Invoke-WebRequest`, `DownloadString`, or `WebClient` with HTTP URLs. |
| SF-CMD-001 | cmd.exe Spawned PowerShell | medium | T1059 | Detects PowerShell launched with `cmd.exe` as parent. |
| SF-RUNDLL32-001 | Suspicious rundll32 Usage | high | T1218.011 | Detects script, URL, or suspicious handler patterns. |
| SF-REGSVR32-001 | Suspicious regsvr32 Usage | high | T1218.010 | Detects scriptlet or remote content indicators. |
| SF-CERTUTIL-001 | certutil File Download | high | T1105 | Detects `certutil` remote file retrieval patterns. |
| SF-MSHTA-001 | mshta Execution | high | T1218.005 | Detects `mshta.exe` execution. |
| SF-TEMP-001 | Execution From Temp Directory | medium | T1204.002 | Detects processes launched from temp paths. |
| SF-STARTUP-001 | Startup Folder Persistence Change | medium | T1547.001 | Detects startup folder creation or modification. |
| SF-NET-001 | Unusual Listening Port | medium | T1571 | Detects new high listening ports outside the common allow-list. |
| SF-SVC-001 | Suspicious Windows Service Creation | high | T1543.003 | Detects services pointing to suspicious binaries or user-writable locations. |

## Safe Test Triggers

Use a lab Windows VM. These examples should trigger telemetry and alerts without performing harmful activity.

```powershell
powershell.exe -EncodedCommand SQBFAFgA
```

```powershell
powershell.exe -Command "Invoke-WebRequest https://example.com -UseBasicParsing | Out-Null"
```

```powershell
cmd.exe /c powershell.exe -NoProfile -Command "Write-Host SentinelForgeTest"
```

```powershell
New-Item "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Startup\sentinelforge-test.txt" -ItemType File
Remove-Item "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\Startup\sentinelforge-test.txt"
```

Avoid running unknown binaries or commands from untrusted sources. The goal is to demonstrate detection behavior in a controlled environment.
