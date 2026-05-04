import { Bell, Database, KeyRound, LayoutDashboard, LogOut, MonitorCog, Server, TerminalSquare } from "lucide-react";
import { NavLink, Outlet, useNavigate } from "react-router-dom";
import { clearToken } from "../api";

const links = [
  { to: "/tenants", label: "Tenants", icon: Database },
  { to: "/agents", label: "Agents", icon: MonitorCog },
  { to: "/events", label: "Events", icon: Server },
  { to: "/alerts", label: "Alerts", icon: Bell },
  { to: "/commands", label: "Commands", icon: TerminalSquare }
];

export function Layout() {
  const navigate = useNavigate();
  return (
    <div className="min-h-screen">
      <aside className="fixed inset-y-0 left-0 hidden w-64 border-r border-slate-200 bg-white lg:block">
        <div className="flex h-16 items-center gap-3 border-b border-slate-200 px-5">
          <div className="flex h-9 w-9 items-center justify-center rounded bg-ink text-white">
            <LayoutDashboard size={18} aria-hidden />
          </div>
          <div>
            <div className="text-sm font-semibold">SentinelForge</div>
            <div className="text-xs text-slate-500">EDR Console</div>
          </div>
        </div>
        <nav className="space-y-1 px-3 py-4">
          {links.map((link) => {
            const Icon = link.icon;
            return (
              <NavLink
                key={link.to}
                to={link.to}
                className={({ isActive }) =>
                  `flex items-center gap-3 rounded px-3 py-2 text-sm font-medium ${
                    isActive ? "bg-slate-900 text-white" : "text-slate-700 hover:bg-slate-100"
                  }`
                }
              >
                <Icon size={17} aria-hidden />
                {link.label}
              </NavLink>
            );
          })}
        </nav>
      </aside>
      <div className="lg:pl-64">
        <header className="sticky top-0 z-20 flex h-16 items-center justify-between border-b border-slate-200 bg-white px-4 lg:px-8">
          <div className="flex items-center gap-3">
            <KeyRound size={18} className="text-signal" aria-hidden />
            <span className="text-sm font-medium text-slate-700">Local operator session</span>
          </div>
          <button
            className="focus-ring inline-flex items-center gap-2 rounded border border-slate-300 bg-white px-3 py-2 text-sm font-medium text-slate-700 hover:bg-slate-50"
            onClick={() => {
              clearToken();
              navigate("/login");
            }}
          >
            <LogOut size={16} aria-hidden />
            Sign out
          </button>
        </header>
        <main className="px-4 py-6 lg:px-8">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
