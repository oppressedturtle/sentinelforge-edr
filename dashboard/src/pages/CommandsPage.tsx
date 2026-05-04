import { FormEvent, useEffect, useState } from "react";
import { api } from "../api";
import { formatDate, JsonBlock, PageHeader, Panel, StatusPill } from "../components/ui";
import type { Agent, CommandRecord } from "../types";

export default function CommandsPage() {
  const [agents, setAgents] = useState<Agent[]>([]);
  const [agentId, setAgentId] = useState("");
  const [commands, setCommands] = useState<CommandRecord[]>([]);
  const [action, setAction] = useState("simulate_isolate_host");
  const [pid, setPid] = useState("");
  const [path, setPath] = useState("");

  useEffect(() => {
    api.agents().then((items) => {
      setAgents(items);
      if (items[0]) setAgentId(items[0].id);
    });
  }, []);

  useEffect(() => {
    if (agentId) api.commands(agentId).then(setCommands);
  }, [agentId]);

  async function submit(event: FormEvent) {
    event.preventDefault();
    const args: Record<string, unknown> = {};
    if (action === "kill_process") args.pid = Number(pid);
    if (action === "quarantine_file") args.path = path;
    await api.sendCommand(agentId, action, args);
    setCommands(await api.commands(agentId));
  }

  return (
    <>
      <PageHeader title="Commands" subtitle="Queue defensive response actions for enrolled agents." />
      <div className="grid gap-4 xl:grid-cols-[380px_1fr]">
        <Panel>
          <form className="space-y-3 p-4" onSubmit={submit}>
            <label className="block">
              <span className="mb-1 block text-sm font-medium text-slate-700">Agent</span>
              <select className="focus-ring w-full rounded border border-slate-300 px-3 py-2 text-sm" value={agentId} onChange={(event) => setAgentId(event.target.value)}>
                {agents.map((agent) => <option key={agent.id} value={agent.id}>{agent.hostname} ({agent.id})</option>)}
              </select>
            </label>
            <label className="block">
              <span className="mb-1 block text-sm font-medium text-slate-700">Action</span>
              <select className="focus-ring w-full rounded border border-slate-300 px-3 py-2 text-sm" value={action} onChange={(event) => setAction(event.target.value)}>
                <option value="simulate_isolate_host">Simulate isolate host</option>
                <option value="kill_process">Kill process</option>
                <option value="quarantine_file">Quarantine file</option>
              </select>
            </label>
            {action === "kill_process" ? <input className="focus-ring w-full rounded border border-slate-300 px-3 py-2 text-sm" placeholder="PID" value={pid} onChange={(event) => setPid(event.target.value)} /> : null}
            {action === "quarantine_file" ? <input className="focus-ring w-full rounded border border-slate-300 px-3 py-2 text-sm" placeholder="C:\\Path\\to\\file.exe" value={path} onChange={(event) => setPath(event.target.value)} /> : null}
            <button className="focus-ring w-full rounded bg-signal px-3 py-2 text-sm font-semibold text-white hover:bg-teal-800">Queue command</button>
          </form>
        </Panel>
        <Panel>
          <div className="divide-y divide-slate-100">
            {commands.map((command) => (
              <details key={command.id}>
                <summary className="grid cursor-pointer gap-3 px-4 py-3 text-sm hover:bg-slate-50 md:grid-cols-[170px_180px_120px_1fr]">
                  <span className="text-slate-500">{formatDate(command.created_at)}</span>
                  <span className="font-medium">{command.action}</span>
                  <StatusPill value={command.status} />
                  <span className="truncate text-slate-600">{command.id}</span>
                </summary>
                <div className="grid gap-4 border-t border-slate-100 bg-slate-50 p-4 md:grid-cols-2">
                  <JsonBlock value={command.arguments} />
                  <JsonBlock value={command.result ?? { status: command.status }} />
                </div>
              </details>
            ))}
          </div>
        </Panel>
      </div>
    </>
  );
}
