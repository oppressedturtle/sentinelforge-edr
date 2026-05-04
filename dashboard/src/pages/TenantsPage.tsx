import { useEffect, useState } from "react";
import { api } from "../api";
import { EmptyState, formatDate, PageHeader, Panel } from "../components/ui";
import type { Tenant } from "../types";

export default function TenantsPage() {
  const [tenants, setTenants] = useState<Tenant[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    api.tenants().then(setTenants).catch((err) => setError(String(err)));
  }, []);

  return (
    <>
      <PageHeader title="Tenants" subtitle="Registered customer or lab workspaces." />
      {error ? <div className="mb-4 rounded border border-red-200 bg-red-50 p-3 text-sm text-red-700">{error}</div> : null}
      <Panel>
        {tenants.length === 0 ? (
          <EmptyState label="No tenants enrolled yet." />
        ) : (
          <table className="w-full text-left text-sm">
            <thead className="border-b border-slate-200 bg-slate-50 text-xs uppercase text-slate-500">
              <tr>
                <th className="px-4 py-3">Tenant ID</th>
                <th className="px-4 py-3">Name</th>
                <th className="px-4 py-3">Created</th>
              </tr>
            </thead>
            <tbody>
              {tenants.map((tenant) => (
                <tr key={tenant.id} className="border-b border-slate-100">
                  <td className="px-4 py-3 font-medium">{tenant.id}</td>
                  <td className="px-4 py-3">{tenant.name}</td>
                  <td className="px-4 py-3 text-slate-600">{formatDate(tenant.created_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Panel>
    </>
  );
}
