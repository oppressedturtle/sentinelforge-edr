import { useEffect, useState } from "react";
import { api } from "../api";
import { formatDate, JsonBlock, PageHeader, Panel, StatusPill } from "../components/ui";
import type { AlertRecord } from "../types";

export default function AlertsPage() {
  const [alerts, setAlerts] = useState<AlertRecord[]>([]);
  const [tenant, setTenant] = useState("");
  const [severity, setSeverity] = useState("");

  function load() {
    const query = new URLSearchParams();
    if (tenant) query.set("tenant_id", tenant);
    if (severity) query.set("severity", severity);
    api.alerts(query.size ? `?${query}` : "").then(setAlerts);
  }

  useEffect(() => load(), []);

  return (
    <>
      <PageHeader title="Alerts" subtitle="Detection results mapped to Windows tradecraft patterns." />
      <div className="mb-4 grid gap-2 md:grid-cols-[200px_160px_120px]">
        <input className="focus-ring rounded border border-slate-300 px-3 py-2 text-sm" placeholder="Tenant" value={tenant} onChange={(event) => setTenant(event.target.value)} />
        <select className="focus-ring rounded border border-slate-300 px-3 py-2 text-sm" value={severity} onChange={(event) => setSeverity(event.target.value)}>
          <option value="">All severities</option>
          <option value="medium">medium</option>
          <option value="high">high</option>
          <option value="critical">critical</option>
        </select>
        <button className="focus-ring rounded bg-ink px-3 py-2 text-sm font-semibold text-white" onClick={load}>Apply</button>
      </div>
      <Panel>
        <div className="divide-y divide-slate-100">
          {alerts.map((alert) => (
            <details key={alert.id}>
              <summary className="grid cursor-pointer gap-3 px-4 py-3 text-sm hover:bg-slate-50 md:grid-cols-[170px_130px_1fr_120px]">
                <span className="text-slate-500">{formatDate(alert.timestamp)}</span>
                <StatusPill value={alert.severity} />
                <span>
                  <span className="font-medium">{alert.rule_name}</span>
                  <span className="ml-2 text-xs text-slate-500">{alert.rule_id}</span>
                </span>
                <span className="text-slate-600">{alert.mitre_attack ?? "No mapping"}</span>
              </summary>
              <div className="space-y-3 border-t border-slate-100 bg-slate-50 p-4">
                <p className="text-sm text-slate-700">{alert.explanation}</p>
                <JsonBlock value={alert.related_event} />
              </div>
            </details>
          ))}
        </div>
      </Panel>
    </>
  );
}
