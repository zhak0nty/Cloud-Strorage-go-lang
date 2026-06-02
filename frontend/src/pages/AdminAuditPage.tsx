import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { client } from "../api/client";
import { formatDate } from "../lib/utils";

interface AuditEvent {
  user_id: string;
  action: string;
  resource_type?: string;
  resource_id?: string;
  ip: string;
  ts: string;
}

interface AuditResponse {
  total: number;
  page: number;
  events: AuditEvent[];
}

export function AdminAuditPage() {
  const [page, setPage] = useState(1);

  const { data, isLoading } = useQuery({
    queryKey: ["audit", page],
    queryFn: () =>
      client.get<AuditResponse>("/admin/audit", { params: { page, page_size: 20 } }).then((r) => r.data),
  });

  return (
    <div className="p-6 space-y-4">
      <h1 className="text-2xl font-bold text-gray-900">Журнал аудита</h1>

      <div className="bg-white rounded-xl border border-gray-200 overflow-hidden">
        <table className="w-full text-sm">
          <thead className="bg-gray-50 border-b border-gray-200">
            <tr>
              {["Пользователь", "Действие", "Ресурс", "IP", "Время"].map((h) => (
                <th key={h} className="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  {h}
                </th>
              ))}
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-100">
            {isLoading ? (
              <tr><td colSpan={5} className="px-4 py-8 text-center text-gray-400">Загрузка...</td></tr>
            ) : data?.events.map((e, i) => (
              <tr key={i} className="hover:bg-gray-50">
                <td className="px-4 py-3 font-mono text-xs text-gray-600 max-w-[120px] truncate">{e.user_id.slice(0, 8)}…</td>
                <td className="px-4 py-3">
                  <span className="px-2 py-0.5 rounded-full bg-gray-100 text-gray-700 text-xs font-medium">{e.action}</span>
                </td>
                <td className="px-4 py-3 text-gray-500 text-xs">{e.resource_type ?? "—"}</td>
                <td className="px-4 py-3 font-mono text-xs text-gray-500">{e.ip}</td>
                <td className="px-4 py-3 text-gray-500 text-xs">{formatDate(e.ts)}</td>
              </tr>
            ))}
          </tbody>
        </table>

        {data && (
          <div className="flex items-center justify-between px-4 py-3 border-t border-gray-200">
            <p className="text-xs text-gray-500">Всего: {data.total}</p>
            <div className="flex gap-2">
              <button
                disabled={page === 1}
                onClick={() => setPage((p) => p - 1)}
                className="px-3 py-1 text-sm rounded border disabled:opacity-40 hover:bg-gray-50"
              >
                ← Пред
              </button>
              <button
                disabled={page * 20 >= data.total}
                onClick={() => setPage((p) => p + 1)}
                className="px-3 py-1 text-sm rounded border disabled:opacity-40 hover:bg-gray-50"
              >
                След →
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
