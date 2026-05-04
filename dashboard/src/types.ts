export type Severity = "info" | "low" | "medium" | "high" | "critical";

export interface Tenant {
  id: string;
  name: string;
  created_at: string;
}

export interface Agent {
  id: string;
  tenant_id: string;
  hostname: string;
  status: string;
  isolation_status: string;
  system_info: Record<string, unknown>;
  capabilities: Record<string, unknown>;
  last_heartbeat: string | null;
  created_at: string;
  updated_at: string;
}

export interface EventRecord {
  id: number;
  tenant_id: string;
  agent_id: string;
  hostname: string;
  timestamp: string;
  event_type: string;
  severity: Severity;
  source: string;
  raw_data: Record<string, unknown>;
  normalized: Record<string, unknown>;
}

export interface AlertRecord {
  id: number;
  tenant_id: string;
  agent_id: string;
  event_id: number;
  timestamp: string;
  rule_id: string;
  rule_name: string;
  severity: Severity;
  mitre_attack: string | null;
  explanation: string;
  related_event: Record<string, unknown>;
  status: string;
}

export interface CommandRecord {
  id: string;
  tenant_id: string;
  agent_id: string;
  action: string;
  arguments: Record<string, unknown>;
  status: string;
  result: Record<string, unknown> | null;
  created_at: string;
  sent_at: string | null;
  completed_at: string | null;
}
