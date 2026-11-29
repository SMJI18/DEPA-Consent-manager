import { Navigate, NavLink, Outlet, Route, Routes, useLocation } from "react-router-dom";
import Access, { Brand } from "./workspace/Access";
import { Activity, Admin, Chart, Exit, Overview, Requests } from "./workspace/icons";
import { PageHeading } from "./workspace/shared";
import { SessionProvider, useSession } from "./workspace/session";
import ConsentWorkspace from "./workspace/ConsentWorkspace";
import AdminWorkspace from "./workspace/AdminWorkspace";
import { ActivityWorkspace, AnalyticsWorkspace } from "./workspace/Records";
import "./workspace/styles.css";

const navigation = [
  ["/dashboard", "Overview", Overview],
  ["/institution", "Requests", Requests, "institution_admin"],
  ["/admin", "Administration", Admin, "system_admin"],
  ["/analytics", "Analytics", Chart],
  ["/audit", "Activity", Activity],
];

function Layout() {
  const { user, checking, signOut } = useSession();
  const { pathname } = useLocation();
  if (checking) return <p className="standalone state" role="status">Checking your session…</p>;
  if (!user) return <Navigate to="/login" replace />;
  const role = { end_user: "Personal account", institution_admin: "Institution admin", system_admin: "System admin" }[user.user_type];
  const title = navigation.find(([path]) => path === pathname)?.[1] || "Workspace";

  return (
    <div className="workspace-layout">
      <a className="skip-link" href="#main-content">Skip to content</a>
      <aside className="sidebar">
        <Brand />
        <nav aria-label="Workspace">
          {navigation.filter(([, , , required]) => !required || user.user_type === required).map(([path, label, Icon]) =>
            <NavLink key={path} to={path}><Icon fontSize="small" /><span>{label}</span></NavLink>
          )}
        </nav>
        <button className="sign-out" onClick={signOut}><Exit fontSize="small" /> Sign out</button>
      </aside>
      <div className="workspace-body">
        <header className="topline">
          <span>{title}</span>
          <div className="account"><span className="avatar" aria-hidden="true">{(user.full_name || user.email)[0].toUpperCase()}</span><div><strong>{user.full_name || user.email}</strong><small>{role}</small></div></div>
        </header>
        <main className="content" id="main-content"><Outlet /></main>
      </div>
    </div>
  );
}

function RoleRoute({ role, children }) {
  const { user } = useSession();
  return user.user_type === role ? children : <PageHeading title="Access unavailable" description="Your account does not have permission to view this page." />;
}

function Home() {
  const { user, checking } = useSession();
  if (checking) return <p className="standalone state" role="status">Checking your session…</p>;
  return <Navigate to={user ? "/dashboard" : "/login"} replace />;
}

export default function App() {
  return (
    <SessionProvider>
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/login" element={<Access key="login" mode="login" />} />
        <Route path="/register" element={<Access key="register" mode="register" />} />
        <Route path="/signup" element={<Access key="signup" mode="signup" />} />
        <Route element={<Layout />}>
          <Route path="/dashboard" element={<ConsentWorkspace />} />
          <Route path="/institution" element={<RoleRoute role="institution_admin"><ConsentWorkspace institution /></RoleRoute>} />
          <Route path="/admin" element={<RoleRoute role="system_admin"><AdminWorkspace /></RoleRoute>} />
          <Route path="/audit" element={<ActivityWorkspace />} />
          <Route path="/analytics" element={<AnalyticsWorkspace />} />
        </Route>
        <Route path="*" element={<main className="standalone"><Brand /><h1>Page not found</h1><NavLink to="/">Return to DEPA</NavLink></main>} />
      </Routes>
    </SessionProvider>
  );
}
