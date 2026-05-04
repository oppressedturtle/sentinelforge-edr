import { useEffect, useState } from "react";
import { api } from "../api";
import { formatDate, JsonBlock, PageHeader, Panel, StatusPill } from "../components/ui";
import type { EventRecord } from "../types";

export default function EventsPage() {
  const [events, setEvents] = useState<EventRecord[]>([]);
  const [tenant, setTenant] = useState("");
  const [severity, setSeverity] = useState("");
  const [eventType, setEventType] = useState("");

  function load() {
    const query = new URLSearchParams();
    if (tenant) query.set("tenant_id", tenant);
    if (severity) query.set("severity", severity);
    if (eventType) query.set("event_type", eventType);
    api.events(query.size ? `?${query}` : "").then(setEvents);
  }

  useEffect(() => load(), []);

  return (
    <>
      <PageHeader title="Events" subtitle="Process, file, network, startup, service, and response telemetry." />
      <div className="mb-4 grid gap-2 md:grid-cols-[200px_160px_220px_120px]">
        <input className="focus-ring rounded border border-slate-300 px-3 py-2 text-sm" placeholder="Tenant" value={tenant} onChange={(event) => setTenant(event.target.value)} />
        <select className="focus-ring rounded border border-slate-300 px-3 py-2 text-sm" value={severity} onChange={(event) => setSeverity(event.target.value)}>
          <option value="">All severities</option>
          <option value="info">info</option>
          <option value="low">low</option>
          <option value="medium">medium</option>
          <option value="high">high</option>
          <option value="critical">critical</option>
        </select>
        <input className="focus-ring rounded border border-slate-300 px-3 py-2 text-sm" placeholder="Event type" value={eventType} onChange={(event) => setEventType(event.target.value)} />
        <button className="focus-ring rounded bg-ink px-3 py-2 text-sm font-semibold text-white" onClick={load}>Apply</button>
      </div>
      <Panel>
        <div className="divide-y divide-slate-100">
          {events.map((event) => (
            <details key={event.id} className="group">
              <summary className="grid cursor-pointer gap-3 px-4 py-3 text-sm hover:bg-slate-50 md:grid-cols-[170px_180px_120px_1fr]">
                <span className="text-slate-500">{formatDate(event.timestamp)}</span>
                <span className="font-medium">{event.event_type}</span>
                <StatusPill value={event.severity} />
                <span className="truncate text-slate-700">{event.hostname} / {event.source}</span>
              </summary>
              <div className="grid gap-4 border-t border-slate-100 bg-slate-50 p-4 md:grid-cols-2">
                <JsonBlock value={event.normalized} />
                <JsonBlock value={event.raw_data} />
              </div>
            </details>
          ))}
        </div>
      </Panel>
    </>
  );
}
