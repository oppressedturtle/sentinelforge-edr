import type { Agent, AlertRecord, CommandRecord, EventRecord, Tenant } from "./types";

const API_BASE = import.meta.env.VITE_API_URL ?? "http://localhost:8443";
const TOKEN_KEY = "sentinelforge_dashboard_token";

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}

export function setToken(token: string): void {
  localStorage.setItem(TOKEN_KEY, token);
}

export function clearToken(): void {
  localStorage.removeItem(TOKEN_KEY);
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set("Content-Type", "application/json");
  const token = getToken();
  if (token) {
    headers.set("X-Dashboard-Token", token);
  }
  const response = await fetch(`${API_BASE}${path}`, { ...init, headers });
  if (!response.ok) {
    const message = await response.text();
    throw new Error(message || response.statusText);
  }
  return response.json() as Promise<T>;
}

export async function login(username: string, password: string): Promise<void> {
  const result = await request<{ token: string }>("/api/auth/login", {
    method: "POST",
    body: JSON.stringify({ username, password })
  });
  setToken(result.token);
}

export const api = {
  tenants: () => request<Tenant[]>("/api/tenants"),
  agents: (filters = "") => request<Agent[]>(`/api/agents${filters}`),
  agent: (agentId: string) => request<Agent>(`/api/agents/${agentId}`),
  agentEvents: (agentId: string) => request<EventRecord[]>(`/api/agents/${agentId}/events`),
  events: (query = "") => request<EventRecord[]>(`/api/events${query}`),
  alerts: (query = "") => request<AlertRecord[]>(`/api/alerts${query}`),
  commands: (agentId: string) => request<CommandRecord[]>(`/api/agents/${agentId}/commands`),
  sendCommand: (agentId: string, action: string, args: Record<string, unknown>) =>
    request<CommandRecord>(`/api/agents/${agentId}/commands`, {
      method: "POST",
      body: JSON.stringify({ action, arguments: args })
    })
};
