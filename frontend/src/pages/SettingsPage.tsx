import { useAuthStore } from "../store/auth";
import { StorageMeter } from "../components/ui/StorageMeter";
import { formatBytes } from "../lib/utils";

export function SettingsPage() {
  const user = useAuthStore((s) => s.user);
  if (!user) return null;

  return (
    <div className="p-6 max-w-xl space-y-6">
      <h1 className="text-2xl font-bold text-gray-900">Настройки</h1>

      <div className="bg-white rounded-xl border border-gray-200 p-6 space-y-4">
        <h2 className="text-sm font-semibold text-gray-700 uppercase tracking-wider">Профиль</h2>
        <div className="grid grid-cols-2 gap-4 text-sm">
          <div>
            <p className="text-gray-500">Имя</p>
            <p className="font-medium text-gray-900">{user.display_name}</p>
          </div>
          <div>
            <p className="text-gray-500">Email</p>
            <p className="font-medium text-gray-900">{user.email}</p>
          </div>
          <div>
            <p className="text-gray-500">Роль</p>
            <p className="font-medium text-gray-900 capitalize">{user.role}</p>
          </div>
          <div>
            <p className="text-gray-500">Дата регистрации</p>
            <p className="font-medium text-gray-900">
              {new Date(user.created_at).toLocaleDateString("ru-RU")}
            </p>
          </div>
        </div>
      </div>

      <div className="bg-white rounded-xl border border-gray-200 p-6 space-y-4">
        <h2 className="text-sm font-semibold text-gray-700 uppercase tracking-wider">Хранилище</h2>
        <StorageMeter used={user.storage_used_bytes} quota={user.storage_quota_bytes} />
        <div className="grid grid-cols-2 gap-4 text-sm">
          <div>
            <p className="text-gray-500">Использовано</p>
            <p className="font-medium">{formatBytes(user.storage_used_bytes)}</p>
          </div>
          <div>
            <p className="text-gray-500">Квота</p>
            <p className="font-medium">{formatBytes(user.storage_quota_bytes)}</p>
          </div>
        </div>
      </div>
    </div>
  );
}
