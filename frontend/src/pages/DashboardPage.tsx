import { useQuery } from "@tanstack/react-query";
import { HardDrive, Files, FolderOpen, TrendingUp } from "lucide-react";
import { authApi } from "../api/auth";
import { filesApi } from "../api/files";
import { StorageMeter } from "../components/ui/StorageMeter";
import { formatBytes } from "../lib/utils";
import { useAuthStore } from "../store/auth";

export function DashboardPage() {
  const user = useAuthStore((s) => s.user);
  const { data: me } = useQuery({
    queryKey: ["me"],
    queryFn: () => authApi.me().then((r) => r.data),
    initialData: user ?? undefined,
  });
  const { data: root } = useQuery({
    queryKey: ["folder", "root"],
    queryFn: () => filesApi.listFolder().then((r) => r.data),
  });

  const stats = [
    {
      icon: Files,
      label: "Файлов",
      value: root?.files.length ?? "—",
      color: "text-brand-600 bg-brand-50",
    },
    {
      icon: FolderOpen,
      label: "Папок",
      value: root?.folders.length ?? "—",
      color: "text-yellow-600 bg-yellow-50",
    },
    {
      icon: HardDrive,
      label: "Использовано",
      value: me ? formatBytes(me.storage_used_bytes) : "—",
      color: "text-purple-600 bg-purple-50",
    },
    {
      icon: TrendingUp,
      label: "Свободно",
      value: me ? formatBytes(me.storage_quota_bytes - me.storage_used_bytes) : "—",
      color: "text-green-600 bg-green-50",
    },
  ];

  return (
    <div className="p-6 space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-gray-900">
          Привет, {me?.display_name} 👋
        </h1>
        <p className="text-sm text-gray-500 mt-1">Вот обзор вашего облачного хранилища</p>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        {stats.map(({ icon: Icon, label, value, color }) => (
          <div key={label} className="bg-white rounded-xl border border-gray-200 p-4 flex items-center gap-4">
            <div className={`p-2.5 rounded-lg ${color}`}>
              <Icon className="w-5 h-5" />
            </div>
            <div>
              <p className="text-xs text-gray-500">{label}</p>
              <p className="text-lg font-semibold text-gray-900">{value}</p>
            </div>
          </div>
        ))}
      </div>

      {/* Storage meter */}
      {me && (
        <div className="bg-white rounded-xl border border-gray-200 p-6">
          <h2 className="text-sm font-medium text-gray-700 mb-4">Хранилище</h2>
          <StorageMeter used={me.storage_used_bytes} quota={me.storage_quota_bytes} />
          <p className="text-xs text-gray-400 mt-2">
            {formatBytes(me.storage_used_bytes)} из {formatBytes(me.storage_quota_bytes)}
          </p>
        </div>
      )}

      {/* Recent files */}
      {root && root.files.length > 0 && (
        <div className="bg-white rounded-xl border border-gray-200 p-6">
          <h2 className="text-sm font-medium text-gray-700 mb-4">Последние файлы</h2>
          <div className="space-y-2">
            {root.files.slice(0, 5).map((f) => (
              <div key={f.id} className="flex items-center gap-3 py-1">
                <div className="flex-1 min-w-0">
                  <p className="text-sm text-gray-900 truncate">{f.name}</p>
                  <p className="text-xs text-gray-400">{formatBytes(f.size_bytes)}</p>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
