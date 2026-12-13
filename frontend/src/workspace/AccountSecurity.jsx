import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { Brand } from "./Access";
import { errorMessage, submit, useSession } from "./session";
import { DateTimeLabel, Feedback, FormError, PageHeading, PasswordField, Section, Table, useResource } from "./shared";

export function RecoverPassword() {
  const [stage, setStage] = useState("request");
  const [email, setEmail] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  async function recover(event) {
    event.preventDefault();
    const data = Object.fromEntries(new FormData(event.currentTarget));
    setBusy(true);
    setError("");
    try {
      await submit(`/auth/password/${stage}`, data);
      setEmail(data.email);
      setStage(stage === "request" ? "reset" : "done");
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setBusy(false);
    }
  }
  return <main className="access">
    <div className="access-brand"><Brand /></div>
    <div className="access-panel"><section className="access-form">
      <h1>Reset your password</h1>
      {stage === "done" ? <p role="status">Your password was updated. Sign in again on any device you use.</p> : <>
        <p>{stage === "request" ? "Enter your account email to request a reset code." : "If an eligible account exists, a reset code will arrive by email. It expires after 20 minutes."}</p>
        <form className="form" onSubmit={recover} key={stage}>
          <label>Email<input name="email" type="email" autoComplete="username" defaultValue={email} required /></label>
          {stage === "reset" && <>
            <label>Reset code<input name="code" autoComplete="one-time-code" minLength={43} maxLength={43} required /></label>
            <PasswordField label="New password" name="new_password" />
          </>}
          <FormError message={error} />
          <button className="primary" disabled={busy}>{stage === "request" ? "Send reset code" : "Update password"}</button>
        </form>
      </>}
      <div className="access-links">
        <Link to="/login">Back to sign in</Link>
        {stage === "reset" && <button className="quiet" type="button" onClick={() => setStage("request")} disabled={busy}>Request another code</button>}
      </div>
    </section></div>
  </main>;
}

const eventLabels = {
  account_registered:"Account registered", account_institution_applied:"Institution application submitted", account_signed_in:"Signed in",
  account_email_verified:"Email verified", account_session_revoked:"Session ended", account_sessions_revoked:"Signed out everywhere",
  account_password_changed:"Password changed", account_password_reset:"Password reset",
};

export default function AccountSecurity() {
  const { user, clearSession } = useSession();
  const navigate = useNavigate();
  const security = useResource("/users/me/security");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [confirmAll, setConfirmAll] = useState(false);
  const [theme,setTheme] = useState(() => localStorage.getItem("depa.theme") || "system");
  async function update(path, data, signInAgain = false) {
    setError("");
    setBusy(true);
    try {
      await submit(path, data);
      if (signInAgain) {
        clearSession();
        navigate("/login", { replace:true });
      } else security.refresh();
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setBusy(false);
    }
  }
  return <>
    <PageHeading title="Account security" description={user.email} />
    <FormError message={error} />
    <Section title="Active sessions" action={<button className="quiet danger" onClick={() => setConfirmAll(true)} disabled={busy}>Sign out everywhere</button>}>
      {confirmAll && <div className="actions inset">
        <p>This will sign out your current session and every other session.</p>
        <button className="danger" disabled={busy} onClick={() => update("/users/me/security/sessions/revoke-all", {}, true)}>Confirm sign out</button>
        <button className="quiet" disabled={busy} onClick={() => setConfirmAll(false)}>Cancel</button>
      </div>}
      <Feedback {...security} value={security.data?.sessions} empty="No active sessions.">
        <Table headers={["Session","Started","Expires","Action"]}>{security.data?.sessions.map((item) => <tr key={item.id}>
          <td>{item.current ? "Current session" : "Other session"}</td><td><DateTimeLabel value={item.created_at} /></td>
          <td><DateTimeLabel value={item.expires_at} /></td><td>{!item.current && <button className="quiet" disabled={busy} onClick={() => update(`/users/me/security/sessions/${item.id}/revoke`)}>Revoke session</button>}</td>
        </tr>)}</Table>
      </Feedback>
    </Section>
    <Section title="Change password">
      <form className="form inset" onSubmit={(event) => {
        event.preventDefault();
        update("/users/me/security/password", Object.fromEntries(new FormData(event.currentTarget)), true);
      }}>
        <div className="form-grid"><PasswordField label="Current password" name="current_password" current /><PasswordField label="New password" name="new_password" /></div>
        <p>Use at least 12 characters. Changing your password signs out all devices.</p>
        <button disabled={busy}>Change password</button>
      </form>
    </Section>
    <Section title="Recent security activity">
      <Feedback {...security} value={security.data?.activity} empty="No security activity has been recorded.">
        <ul className="timeline">{security.data?.activity.map((event, index) => <li key={event.created_at + index}>
          <strong>{eventLabels[event.action] || "Account updated"}</strong><DateTimeLabel value={event.created_at} />
        </li>)}</ul>
      </Feedback>
    </Section>
    <Section title="Appearance">
      <div className="inset"><label htmlFor="appearance-theme">Theme</label><select id="appearance-theme" value={theme} onChange={(event) => {
        setTheme(event.target.value);
        localStorage.setItem("depa.theme",event.target.value);
        window.dispatchEvent(new Event("depa:theme"));
      }}><option value="system">System preference</option><option value="light">Light</option><option value="dark">Dark</option></select></div>
    </Section>
  </>;
}
