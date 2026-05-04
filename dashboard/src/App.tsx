import { Navigate, Route, Routes } from "react-router-dom";
import { getToken } from "./api";
import { Layout } from "./components/Layout";
import AgentDetailsPage from "./pages/AgentDetailsPage";
import AgentsPage from "./pages/AgentsPage";
import AlertsPage from "./pages/AlertsPage";
import CommandsPage from "./pages/CommandsPage";
import EventsPage from "./pages/EventsPage";
import LoginPage from "./pages/LoginPage";
import TenantsPage from "./pages/TenantsPage";

function RequireAuth({ children }: { children: JSX.Element }) {
  return getToken() ? children : <Navigate to="/login" replace />;
}

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route
        path="/"
        element={
          <RequireAuth>
            <Layout />
          </RequireAuth>
        }
      >
        <Route index element={<Navigate to="/agents" replace />} />
        <Route path="tenants" element={<TenantsPage />} />
        <Route path="agents" element={<AgentsPage />} />
        <Route path="agents/:agentId" element={<AgentDetailsPage />} />
        <Route path="events" element={<EventsPage />} />
        <Route path="alerts" element={<AlertsPage />} />
        <Route path="commands" element={<CommandsPage />} />
      </Route>
    </Routes>
  );
}
