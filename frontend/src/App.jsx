import { useEffect, useState } from "react";
import { Navigate, NavLink, Outlet, Route, Routes, useLocation } from "react-router-dom";
import { Brand } from "./workspace/AccessLayout";
import Access, { VerifyEmail } from "./workspace/Access";
import { Activity, Admin, Chart, Exit, LockKeyhole, Overview, Requests } from "./workspace/icons";
import { PageHeading } from "./workspace/shared";
import AccountSecurity, { RecoverPassword } from "./workspace/AccountSecurity";
import PrivacyWorkspace from "./workspace/PrivacyWorkspace";
import IntegrationWorkspace from "./workspace/IntegrationWorkspace";
import { SessionProvider, useSession } from "./workspace/session";
import ConsentWorkspace from "./workspace/ConsentWorkspace";
import AdminWorkspace from "./workspace/AdminWorkspace";
import { ActivityWorkspace, AnalyticsWorkspace } from "./workspace/Records";
import { InboxWorkspace, RequestWorkspace, ReceiptWorkspace } from "./workspace/Inbox";
import { errorMessage } from "./workspace/session";
import { FormError, useResource } from "./workspace/shared";
import "./workspace/styles.css";
import "./workspace/access.css";

const navigation = [
  ["/dashboard", "Overview", Overview],
  ["/privacy", "Privacy", LockKeyhole, "end_user"],
  ["/institution", "Requests", Requests, "institution_admin"],
  ["/integration", "Integration", Admin, "institution_admin"],
  ["/admin", "Administration", Admin, "system_admin"],
  ["/analytics", "Analytics", Chart],
  ["/audit", "Activity", Activity],
];

function Theme() {
  useEffect(() => {
    const preference = window.matchMedia("(prefers-color-scheme: dark)");
    const update = () => {
      const theme = localStorage.getItem("depa.theme") || "system";
      document.documentElement.dataset.theme = theme === "dark" || (theme === "system" && preference.matches) ? "dark" : "light";
    };
    update();
    preference.addEventListener("change", update);
    window.addEventListener("depa:theme", update);
    window.addEventListener("storage", update);
    return () => {
      preference.removeEventListener("change", update);
      window.removeEventListener("depa:theme", update);
      window.removeEventListener("storage", update);
    };
  }, []);
  return null;
}

function Layout() {
  const { user, checking, sessionError, signOut } = useSession();
  const { pathname } = useLocation();
  const [logoutError,setLogoutError] = useState("");
  const [ending,setEnding] = useState(false);
  async function endSession() {
    setEnding(true);
    setLogoutError("");
    try { await signOut(); } catch (error) { setLogoutError(errorMessage(error)); }
    finally { setEnding(false); }
  }
  if (checking || sessionError) return <SessionStatus />;
  if (!user) return <Navigate to="/login" replace />;
  const role = { end_user: "Personal account", institution_admin: "Institution admin", system_admin: "System admin" }[user.user_type];
  const title = navigation.find(([path]) => path === pathname)?.[1] || (
    pathname.startsWith("/requests/") ? "Request" : pathname.startsWith("/receipts/") ? "Receipt" :
    pathname === "/account" ? "Account" : "Workspace"
  );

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
        <button className="sign-out" onClick={endSession} disabled={ending}><Exit fontSize="small" /> Sign out</button>
      </aside>
      <div className="workspace-body">
        <header className="topline">
          <span>{title}</span>
          <InboxLink /><NavLink className="account" to="/account"><span className="avatar" aria-hidden="true">{(user.full_name || user.email)[0].toUpperCase()}</span><div><strong>{user.full_name || user.email}</strong><small>{role}</small></div></NavLink>
        </header>
        <main className="content" id="main-content" tabIndex={-1}><FormError message={logoutError} /><Outlet /></main>
      </div>
    </div>
  );
}

function InboxLink() {
  const inbox = useResource("/users/me/notifications", 20000);
  useEffect(() => {
    window.addEventListener("depa:inbox",inbox.refresh);
    return () => window.removeEventListener("depa:inbox",inbox.refresh);
  },[inbox.refresh]);
  return <NavLink className="inbox-link" to="/notifications">Notifications{inbox.data?.unread > 0 && <strong aria-label={`${inbox.data.unread} unread`}>{inbox.data.unread}</strong>}</NavLink>;
}

function RoleRoute({ role, children }) {
  const { user } = useSession();
  return user.user_type === role ? children : <PageHeading title="Access unavailable" description="Your account does not have permission to view this page." />;
}

function Home() {
  const { user, checking, sessionError } = useSession();
  if (checking || sessionError) return <SessionStatus />;
  return <Navigate to={user ? "/dashboard" : "/login"} replace />;
}

function SessionStatus() {
  const { sessionError, retrySession } = useSession();
  if (!sessionError) return <p className="standalone state" role="status">Checking your session…</p>;
  return <div className="standalone">
    <FormError message={sessionError} />
    <button type="button" className="primary" onClick={retrySession}>Retry session check</button>
  </div>;
}

export default function App() {
  return (
    <SessionProvider>
      <Theme />
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/login" element={<Access key="login" mode="login" />} />
        <Route path="/verify-email" element={<VerifyEmail />} />
        <Route path="/recover" element={<RecoverPassword />} />
        <Route path="/register" element={<Access key="register" mode="register" />} />
        <Route path="/signup" element={<Access key="signup" mode="signup" />} />
        <Route element={<Layout />}>
          <Route path="/dashboard" element={<ConsentWorkspace />} />
          <Route path="/institution" element={<RoleRoute role="institution_admin"><ConsentWorkspace institution /></RoleRoute>} />
          <Route path="/integration" element={<RoleRoute role="institution_admin"><IntegrationWorkspace /></RoleRoute>} />
          <Route path="/admin" element={<RoleRoute role="system_admin"><AdminWorkspace /></RoleRoute>} />
          <Route path="/account" element={<AccountSecurity />} />
          <Route path="/privacy" element={<RoleRoute role="end_user"><PrivacyWorkspace /></RoleRoute>} />
          <Route path="/notifications" element={<InboxWorkspace />} />
          <Route path="/requests/:id" element={<RequestWorkspace />} />
          <Route path="/receipts/:id" element={<ReceiptWorkspace />} />
          <Route path="/audit" element={<ActivityWorkspace />} />
          <Route path="/analytics" element={<AnalyticsWorkspace />} />
        </Route>
        <Route path="*" element={<main className="standalone"><Brand /><h1>Page not found</h1><NavLink to="/">Return to DEPA</NavLink></main>} />
      </Routes>
    </SessionProvider>
  );
}
