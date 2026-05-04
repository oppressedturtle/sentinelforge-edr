from __future__ import annotations

import re
from dataclasses import dataclass
from typing import Any, Callable


@dataclass(frozen=True)
class DetectionAlert:
    rule_id: str
    rule_name: str
    severity: str
    mitre_attack: str | None
    explanation: str
    related_event: dict[str, Any]


@dataclass(frozen=True)
class Rule:
    rule_id: str
    rule_name: str
    severity: str
    mitre_attack: str | None
    explanation: str
    predicate: Callable[[dict[str, Any]], bool]

    def evaluate(self, event: dict[str, Any]) -> DetectionAlert | None:
        if not self.predicate(event):
            return None
        return DetectionAlert(
            rule_id=self.rule_id,
            rule_name=self.rule_name,
            severity=self.severity,
            mitre_attack=self.mitre_attack,
            explanation=self.explanation,
            related_event=event,
        )


def run_detections(event: dict[str, Any]) -> list[DetectionAlert]:
    return [alert for rule in RULES if (alert := rule.evaluate(event)) is not None]


def field(event: dict[str, Any], name: str) -> str:
    raw = event.get("raw_data") or {}
    normalized = event.get("normalized") or {}
    value = normalized.get(name, raw.get(name, ""))
    if value is None:
        return ""
    return str(value)


def text_blob(event: dict[str, Any]) -> str:
    pieces = [
        event.get("event_type", ""),
        field(event, "name"),
        field(event, "process_name"),
        field(event, "exe"),
        field(event, "cmdline"),
        field(event, "command_line"),
        field(event, "path"),
        field(event, "binary_path"),
    ]
    return " ".join(str(piece) for piece in pieces if piece).lower()


def is_process_event(event: dict[str, Any]) -> bool:
    return event.get("event_type") in {"process_start", "process_creation"}


def process_name(event: dict[str, Any]) -> str:
    name = field(event, "name") or field(event, "process_name")
    return name.lower()


def cmdline(event: dict[str, Any]) -> str:
    return (field(event, "cmdline") or field(event, "command_line")).lower()


def has_powershell(event: dict[str, Any]) -> bool:
    blob = text_blob(event)
    return "powershell.exe" in blob or "pwsh.exe" in blob or re.search(r"\bpowershell\b|\bpwsh\b", blob) is not None


def listening_port(event: dict[str, Any]) -> int | None:
    raw = event.get("raw_data") or {}
    normalized = event.get("normalized") or {}
    value = normalized.get("local_port") or raw.get("local_port")
    if value is None:
        local_address = str(normalized.get("local_address") or raw.get("local_address") or "")
        match = re.search(r":(\d+)$", local_address)
        value = match.group(1) if match else None
    try:
        return int(value) if value is not None else None
    except (TypeError, ValueError):
        return None


COMMON_LISTENING_PORTS = {22, 53, 80, 135, 139, 389, 443, 445, 3389, 5985, 5986, 8080, 8443}


RULES: list[Rule] = [
    Rule(
        "SF-PS-001",
        "PowerShell Encoded Command",
        "high",
        "T1059.001",
        "PowerShell was launched with encoded command arguments, a common obfuscation pattern.",
        lambda e: is_process_event(e)
        and has_powershell(e)
        and re.search(r"-(enc|encodedcommand|e)\b", cmdline(e)) is not None,
    ),
    Rule(
        "SF-PS-002",
        "PowerShell Remote Download",
        "high",
        "T1105",
        "PowerShell command line contains remote download indicators.",
        lambda e: is_process_event(e)
        and has_powershell(e)
        and ("http://" in cmdline(e) or "https://" in cmdline(e))
        and any(token in cmdline(e) for token in ["invoke-webrequest", "iwr", "wget", "curl", "downloadstring", "webclient"]),
    ),
    Rule(
        "SF-CMD-001",
        "cmd.exe Spawned PowerShell",
        "medium",
        "T1059",
        "PowerShell appears to have been launched by cmd.exe.",
        lambda e: is_process_event(e)
        and has_powershell(e)
        and field(e, "parent_name").lower() in {"cmd.exe", "cmd"},
    ),
    Rule(
        "SF-RUNDLL32-001",
        "Suspicious rundll32 Usage",
        "high",
        "T1218.011",
        "rundll32 was launched with script, URL, or uncommon handler indicators.",
        lambda e: is_process_event(e)
        and "rundll32" in process_name(e)
        and any(token in cmdline(e) for token in ["javascript:", "http://", "https://", "url.dll", "shell32.dll,shellexec_rundll"]),
    ),
    Rule(
        "SF-REGSVR32-001",
        "Suspicious regsvr32 Usage",
        "high",
        "T1218.010",
        "regsvr32 was launched with scriptlet or remote content indicators.",
        lambda e: is_process_event(e)
        and "regsvr32" in process_name(e)
        and any(token in cmdline(e) for token in ["scrobj.dll", "/i:http", "/i:https", "http://", "https://"]),
    ),
    Rule(
        "SF-CERTUTIL-001",
        "certutil File Download",
        "high",
        "T1105",
        "certutil command line suggests remote file retrieval.",
        lambda e: is_process_event(e)
        and "certutil" in process_name(e)
        and ("http://" in cmdline(e) or "https://" in cmdline(e))
        and any(token in cmdline(e) for token in ["-urlcache", "-split", "-f"]),
    ),
    Rule(
        "SF-MSHTA-001",
        "mshta Execution",
        "high",
        "T1218.005",
        "mshta was executed, which is often abused to run script content.",
        lambda e: is_process_event(e) and ("mshta" in process_name(e) or re.search(r"\bmshta(\.exe)?\b", cmdline(e)) is not None),
    ),
    Rule(
        "SF-TEMP-001",
        "Execution From Temp Directory",
        "medium",
        "T1204.002",
        "A process launched from a temporary or user-writable temp directory.",
        lambda e: is_process_event(e)
        and any(token in text_blob(e) for token in [r"\windows\temp", r"\appdata\local\temp", "/tmp/", "/temp/"]),
    ),
    Rule(
        "SF-STARTUP-001",
        "Startup Folder Persistence Change",
        "medium",
        "T1547.001",
        "A startup folder file was created or modified.",
        lambda e: e.get("event_type") == "startup_folder_change",
    ),
    Rule(
        "SF-NET-001",
        "Unusual Listening Port",
        "medium",
        "T1571",
        "A new listening port appeared outside the common administrative and web service set.",
        lambda e: e.get("event_type") == "listening_port"
        and (port := listening_port(e)) is not None
        and port not in COMMON_LISTENING_PORTS
        and port >= 1024,
    ),
    Rule(
        "SF-SVC-001",
        "Suspicious Windows Service Creation",
        "high",
        "T1543.003",
        "A new service points to PowerShell, script hosts, or a user-writable path.",
        lambda e: e.get("event_type") == "service_created"
        and any(token in text_blob(e) for token in ["powershell", "cmd.exe", "mshta", "rundll32", r"\users\\", r"\windows\temp", r"\appdata\local\temp"]),
    ),
]
