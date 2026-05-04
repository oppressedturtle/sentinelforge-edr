import type { ReactNode } from "react";

export function PageHeader({ title, subtitle }: { title: string; subtitle?: string }) {
  return (
    <div className="mb-5 flex flex-col justify-between gap-3 md:flex-row md:items-end">
      <div>
        <h1 className="text-2xl font-semibold tracking-normal text-ink">{title}</h1>
        {subtitle ? <p className="mt-1 text-sm text-slate-600">{subtitle}</p> : null}
      </div>
    </div>
  );
}

export function Panel({ children }: { children: ReactNode }) {
  return <section className="rounded border border-slate-200 bg-white shadow-sm">{children}</section>;
}

export function EmptyState({ label }: { label: string }) {
  return <div className="p-8 text-center text-sm text-slate-500">{label}</div>;
}

export function StatusPill({ value }: { value: string }) {
  const color =
    value === "online"
      ? "bg-emerald-50 text-emerald-700 ring-emerald-200"
      : value === "offline"
        ? "bg-slate-100 text-slate-600 ring-slate-200"
        : value === "critical" || value === "high"
          ? "bg-red-50 text-red-700 ring-red-200"
          : value === "medium"
            ? "bg-amber-50 text-amber-700 ring-amber-200"
            : "bg-sky-50 text-sky-700 ring-sky-200";
  return <span className={`inline-flex rounded px-2 py-1 text-xs font-medium ring-1 ${color}`}>{value}</span>;
}

export function JsonBlock({ value }: { value: unknown }) {
  return (
    <pre className="max-h-72 overflow-auto rounded bg-slate-950 p-3 text-xs leading-5 text-slate-100">
      {JSON.stringify(value, null, 2)}
    </pre>
  );
}

export function formatDate(value: string | null): string {
  if (!value) return "Never";
  return new Intl.DateTimeFormat(undefined, {
    dateStyle: "medium",
    timeStyle: "short"
  }).format(new Date(value));
}
