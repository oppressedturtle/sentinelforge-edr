import { RefreshCw, Search } from "lucide-react";
import { useCallback, useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../api";
import { EmptyState, formatDate, PageHeader, Panel, StatusPill } from "../components/ui";
import type { Agent } from "../types";

export default function AgentsPage() {
  const [agents, setAgents] = useState<Agent[]>([]);
  const [hostname, setHostname] = useState("");
  const [tenant, setTenant] = useState("");
  const [error, setError] = useState("");

  const load = useCallback(() => {
    const query = new URLSearchParams();
    if (hostname) query.set("hostname", hostname);
    if (tenant) query.set("tenant_id", tenant);
    api
      .agents(query.size ? `?${query}` : "")
      .then(setAgents)
      .catch((err) => setError(String(err)));
  }, [hostname, tenant]);

  useEffect(() => load(), [load]);

  return (
    <>
      <PageHeader title="Agents" subtitle="Endpoint health, enrollment status, and last heartbeat." />
      <div className="mb-4 flex flex-col gap-2 md:flex-row">
        <div className="relative md:w-72">
          <Search className="pointer-events-none absolute left-3 top-2.5 text-slate-400" size={16} aria-hidden />
          <input className="focus-ring w-full rounded border border-slate-300 py-2 pl-9 pr-3 text-sm" placeholder="Hostname" value={hostname} onChange={(event) => setHostname(event.target.value)} />
        </div>
        <input className="focus-ring rounded border border-slate-300 px-3 py-2 text-sm md:w-56" placeholder="Tenant ID" value={tenant} onChange={(event) => setTenant(event.target.value)} />
        <button className="focus-ring inline-flex items-center gap-2 rounded border border-slate-300 bg-white px-3 py-2 text-sm font-medium hover:bg-slate-50" onClick={load}>
          <RefreshCw size={15} aria-hidden />
          Refresh
        </button>
      </div>
      {error ? <div className="mb-4 rounded border border-red-200 bg-red-50 p-3 text-sm text-red-700">{error}</div> : null}
      <Panel>
        {agents.length === 0 ? (
          <EmptyState label="No agents enrolled yet." />
        ) : (
          <table className="w-full text-left text-sm">
            <thead className="border-b border-slate-200 bg-slate-50 text-xs uppercase text-slate-500">
              <tr>
                <th className="px-4 py-3">Hostname</th>
                <th className="px-4 py-3">Tenant</th>
                <th className="px-4 py-3">Status</th>
                <th className="px-4 py-3">Isolation</th>
                <th className="px-4 py-3">Last Heartbeat</th>
              </tr>
            </thead>
            <tbody>
              {agents.map((agent) => (
                <tr key={agent.id} className="border-b border-slate-100 hover:bg-slate-50">
                  <td className="px-4 py-3">
                    <Link className="font-medium text-signal hover:underline" to={`/agents/${agent.id}`}>
                      {agent.hostname}
                    </Link>
                    <div className="text-xs text-slate-500">{agent.id}</div>
                  </td>
                  <td className="px-4 py-3">{agent.tenant_id}</td>
                  <td className="px-4 py-3"><StatusPill value={agent.status} /></td>
                  <td className="px-4 py-3 text-slate-700">{agent.isolation_status}</td>
                  <td className="px-4 py-3 text-slate-600">{formatDate(agent.last_heartbeat)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Panel>
    </>
  );
}
