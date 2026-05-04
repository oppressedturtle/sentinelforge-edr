import { Play, ShieldAlert } from "lucide-react";
import { FormEvent, useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import { api } from "../api";
import { formatDate, JsonBlock, PageHeader, Panel, StatusPill } from "../components/ui";
import type { Agent, EventRecord } from "../types";

export default function AgentDetailsPage() {
  const { agentId = "" } = useParams();
  const [agent, setAgent] = useState<Agent | null>(null);
  const [events, setEvents] = useState<EventRecord[]>([]);
  const [action, setAction] = useState("simulate_isolate_host");
  const [pid, setPid] = useState("");
  const [path, setPath] = useState("");
  const [message, setMessage] = useState("");

  useEffect(() => {
    if (!agentId) return;
    api.agent(agentId).then(setAgent);
    api.agentEvents(agentId).then(setEvents);
  }, [agentId]);

  async function sendCommand(event: FormEvent) {
    event.preventDefault();
    const args: Record<string, unknown> = {};
    if (action === "kill_process") args.pid = Number(pid);
    if (action === "quarantine_file") args.path = path;
    const command = await api.sendCommand(agentId, action, args);
    setMessage(`Queued ${command.action} command ${command.id}`);
  }

  if (!agent) {
    return <PageHeader title="Agent Details" subtitle="Loading endpoint record." />;
  }

  return (
    <>
      <PageHeader title={agent.hostname} subtitle={`${agent.tenant_id} / ${agent.id}`} />
      <div className="grid gap-4 xl:grid-cols-[1fr_380px]">
        <div className="space-y-4">
          <Panel>
            <div className="grid gap-4 p-4 md:grid-cols-4">
              <div>
                <div className="text-xs uppercase text-slate-500">Status</div>
                <div className="mt-1"><StatusPill value={agent.status} /></div>
              </div>
              <div>
                <div className="text-xs uppercase text-slate-500">Isolation</div>
                <div className="mt-1 text-sm font-medium">{agent.isolation_status}</div>
              </div>
              <div>
                <div className="text-xs uppercase text-slate-500">Last Heartbeat</div>
                <div className="mt-1 text-sm font-medium">{formatDate(agent.last_heartbeat)}</div>
              </div>
              <div>
                <div className="text-xs uppercase text-slate-500">Agent Version</div>
                <div className="mt-1 text-sm font-medium">{String(agent.system_info.agent_version ?? "unknown")}</div>
              </div>
            </div>
          </Panel>
          <Panel>
            <div className="border-b border-slate-200 px-4 py-3 text-sm font-semibold">Recent Events</div>
            <div className="divide-y divide-slate-100">
              {events.slice(0, 20).map((event) => (
                <div key={event.id} className="grid gap-3 px-4 py-3 text-sm md:grid-cols-[180px_160px_1fr]">
                  <span className="text-slate-500">{formatDate(event.timestamp)}</span>
                  <span className="font-medium">{event.event_type}</span>
                  <span className="truncate text-slate-700">{JSON.stringify(event.normalized)}</span>
                </div>
              ))}
            </div>
          </Panel>
        </div>
        <div className="space-y-4">
          <Panel>
            <form onSubmit={sendCommand} className="space-y-3 p-4">
              <div className="flex items-center gap-2 text-sm font-semibold">
                <ShieldAlert size={16} className="text-ember" aria-hidden />
                Response Command
              </div>
              <select className="focus-ring w-full rounded border border-slate-300 px-3 py-2 text-sm" value={action} onChange={(event) => setAction(event.target.value)}>
                <option value="simulate_isolate_host">Simulate isolate host</option>
                <option value="kill_process">Kill process</option>
                <option value="quarantine_file">Quarantine file</option>
              </select>
              {action === "kill_process" ? <input className="focus-ring w-full rounded border border-slate-300 px-3 py-2 text-sm" placeholder="PID" value={pid} onChange={(event) => setPid(event.target.value)} /> : null}
              {action === "quarantine_file" ? <input className="focus-ring w-full rounded border border-slate-300 px-3 py-2 text-sm" placeholder="C:\\Path\\to\\file.exe" value={path} onChange={(event) => setPath(event.target.value)} /> : null}
              <button className="focus-ring inline-flex w-full items-center justify-center gap-2 rounded bg-ink px-3 py-2 text-sm font-semibold text-white hover:bg-slate-700">
                <Play size={15} aria-hidden />
                Queue command
              </button>
              {message ? <div className="rounded bg-emerald-50 p-2 text-sm text-emerald-700">{message}</div> : null}
            </form>
          </Panel>
          <Panel>
            <div className="border-b border-slate-200 px-4 py-3 text-sm font-semibold">System Info</div>
            <div className="p-4"><JsonBlock value={agent.system_info} /></div>
          </Panel>
        </div>
      </div>
    </>
  );
}
