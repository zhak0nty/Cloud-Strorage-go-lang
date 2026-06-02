import { NavLink, useNavigate } from "react-router-dom";
import { Cloud, FolderOpen, Home, Settings, LogOut, Shield } from "lucide-react";
import { useAuthStore } from "../../store/auth";
import { authApi } from "../../api/auth";
import { StorageMeter } from "../ui/StorageMeter";

export function AppLayout({ children }: { children: React.ReactNode }) {
  const { user, clearAuth, refreshToken } = useAuthStore();
  const navigate = useNavigate();

  const handleLogout = async () => {
    if (refreshToken) {
      try { await authApi.logout(refreshToken); } catch { /* ignore */ }
    }
    clearAuth();
    navigate("/login");
  };

  const nav = [
    { to: "/dashboard", icon: Home,       label: "Главная" },
    { to: "/drive",     icon: FolderOpen,  label: "Мои файлы" },
    { to: "/settings",  icon: Settings,    label: "Настройки" },
  ];

  return (
    <div className="flex h-screen bg-gray-50">
      {/* Sidebar */}
      <aside className="w-60 flex flex-col bg-white border-r border-gray-200 shrink-0">
        {/* Logo */}
        <div className="flex items-center gap-2 px-4 h-14 border-b border-gray-200">
          <Cloud className="w-6 h-6 text-brand-600" />
          <span className="font-semibold text-gray-900 text-lg">GoCloud</span>
        </div>

        {/* Nav */}
        <nav className="flex-1 px-3 py-4 space-y-1">
          {nav.map(({ to, icon: Icon, label }) => (
            <NavLink
              key={to}
              to={to}
              className={({ isActive }) =>
                `flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-colors ${
                  isActive
                    ? "bg-brand-50 text-brand-700"
                    : "text-gray-600 hover:bg-gray-100 hover:text-gray-900"
                }`
              }
            >
              <Icon className="w-4 h-4" />
              {label}
            </NavLink>
          ))}
          {user?.role === "admin" && (
            <NavLink
              to="/admin/audit"
              className={({ isActive }) =>
                `flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition-colors ${
                  isActive ? "bg-brand-50 text-brand-700" : "text-gray-600 hover:bg-gray-100"
                }`
              }
            >
              <Shield className="w-4 h-4" />
              Аудит
            </NavLink>
          )}
        </nav>

        {/* User area */}
        <div className="px-4 py-4 border-t border-gray-200 space-y-3">
          {user && (
            <StorageMeter
              used={user.storage_used_bytes}
              quota={user.storage_quota_bytes}
            />
          )}
          <div className="flex items-center justify-between">
            <div className="min-w-0">
              <p className="text-sm font-medium text-gray-900 truncate">{user?.display_name}</p>
              <p className="text-xs text-gray-500 truncate">{user?.email}</p>
            </div>
            <button
              onClick={handleLogout}
              className="p-1.5 rounded-lg text-gray-500 hover:bg-gray-100 hover:text-gray-900 transition-colors"
              title="Выйти"
            >
              <LogOut className="w-4 h-4" />
            </button>
          </div>
        </div>
      </aside>

      {/* Main */}
      <main className="flex-1 overflow-auto">
        {children}
      </main>
    </div>
  );
}
