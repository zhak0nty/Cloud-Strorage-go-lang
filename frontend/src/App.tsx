import { Navigate, Route, Routes } from "react-router-dom";
import { useAuthStore } from "./store/auth";
import { AppLayout } from "./components/layout/AppLayout";
import { LoginPage } from "./pages/LoginPage";
import { RegisterPage } from "./pages/RegisterPage";
import { DrivePage } from "./pages/DrivePage";
import { DashboardPage } from "./pages/DashboardPage";
import { SettingsPage } from "./pages/SettingsPage";
import { AdminAuditPage } from "./pages/AdminAuditPage";

function RequireAuth({ children }: { children: React.ReactNode }) {
  const token = useAuthStore((s) => s.accessToken);
  if (!token) return <Navigate to="/login" replace />;
  return <AppLayout>{children}</AppLayout>;
}

function RequireAdmin({ children }: { children: React.ReactNode }) {
  const user = useAuthStore((s) => s.user);
  if (user?.role !== "admin") return <Navigate to="/drive" replace />;
  return <>{children}</>;
}

export default function App() {
  return (
    <Routes>
      <Route path="/login"    element={<LoginPage />} />
      <Route path="/register" element={<RegisterPage />} />

      <Route path="/dashboard" element={<RequireAuth><DashboardPage /></RequireAuth>} />
      <Route path="/drive"     element={<RequireAuth><DrivePage /></RequireAuth>} />
      <Route path="/settings"  element={<RequireAuth><SettingsPage /></RequireAuth>} />
      <Route path="/admin/audit" element={
        <RequireAuth><RequireAdmin><AdminAuditPage /></RequireAdmin></RequireAuth>
      } />

      <Route path="*" element={<Navigate to="/drive" replace />} />
    </Routes>
  );
}
