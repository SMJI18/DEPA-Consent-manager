import { useState } from "react";
import { Link, Navigate, useLocation, useNavigate } from "react-router-dom";
import { LockKeyhole } from "./icons";
import { errorMessage, submit, useSession } from "./session";
import { FormError, PasswordField } from "./shared";

export function Brand() {
  return <Link className="brand" to="/"><span className="brand-mark"><LockKeyhole /></span><span>DEPA <small>Consent Manager</small></span></Link>;
}

const forms = {
  login: ["Sign in", "Use the email associated with your account.", "Sign in"],
  register: ["Create an account", "Create a personal account to review consent requests.", "Create account"],
  signup: ["Register your institution", "A system administrator will review your application before you can sign in.", "Submit application"],
};

export default function Access({ mode }) {
  const { user, signIn, checking } = useSession();
  const navigate = useNavigate();
  const [error, setError] = useState("");
  const [pending, setPending] = useState(false);
  const [title, description, action] = forms[mode];

  async function handleSubmit(event) {
    event.preventDefault();
    setError("");
    setPending(true);
    const data = Object.fromEntries(new FormData(event.currentTarget));
    try {
      if (mode === "login") {
        await signIn(data);
        navigate("/dashboard", { replace: true });
      } else if (mode === "register") {
        await submit("/users", data);
        navigate("/verify-email", { state: { email: data.email } });
      } else {
        if (data.password !== data.confirm_password) {
          setError("The passwords do not match.");
          return;
        }
        delete data.confirm_password;
        await submit("/organizations/signup", data);
        navigate("/verify-email", { state: { email: data.admin_email, institution: true } });
      }
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setPending(false);
    }
  }

  if (!checking && user) return <Navigate to="/dashboard" replace />;

  return (
    <main className="access">
      <div className="access-brand"><Brand /></div>
      <div className="access-panel access-panel-split">
          <aside className="access-context">
            <h2>Manage consent for data access</h2>
            <p>Review the fields an institution requests, choose what to share, and change your permissions at any time.</p>
            <p>Institutions can request consent and verify it before releasing or using protected information.</p>
          </aside>
          <section className="access-form">
            <h1>{title}</h1>
            <p>{description}</p>
            <form className="form" onSubmit={handleSubmit}>
              {mode === "signup" && (
                <>
                  <label>Institution name<input name="organization_name" required maxLength={120} /></label>
                  <label>Institution email<input name="contact_email" type="email" required /></label>
                  <label>Administrator name<input name="admin_name" autoComplete="name" required maxLength={120} /></label>
                </>
              )}
              {mode === "register" && <label>Full name<input name="full_name" autoComplete="name" required maxLength={120} /></label>}
              <label>{mode === "signup" ? "Administrator email" : "Email"}<input name={mode === "signup" ? "admin_email" : "email"} type="email" autoComplete="username" required /></label>
              <PasswordField current={mode === "login"} />
              {mode === "signup" && <label>Confirm password<input name="confirm_password" type="password" autoComplete="new-password" required /></label>}
              {mode !== "login" && <small>Use at least 12 characters.</small>}
              <FormError message={error} />
              <button className="primary" disabled={pending}>{pending ? "Submitting…" : action}</button>
            </form>
            <div className="access-links">
              {mode !== "login" && <Link to="/login">Back to sign in</Link>}
              {mode === "login" && <><Link to="/recover">Forgot your password?</Link><Link to="/register">Create a personal account</Link><Link to="/signup">Register an institution</Link><Link to="/verify-email">Verify your email</Link></>}
            </div>
          </section>
      </div>
    </main>
  );
}

export function VerifyEmail() {
  const { state } = useLocation();
  const [email,setEmail] = useState(state?.email || "");
  const [pending,setPending] = useState(false);
  const [done,setDone] = useState(false);
  const [message,setMessage] = useState("");
  const [error,setError] = useState("");

  async function send(path, data) {
    setPending(true);
    setError("");
    setMessage("");
    try {
      await submit(path, data);
      if (path.endsWith("/verify")) setDone(true);
      else setMessage("If this account needs verification, a new code was requested.");
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setPending(false);
    }
  }

  return (
    <main className="access">
      <div className="access-brand"><Brand /></div>
      <div className="access-panel"><section className="access-form">
        <h1>{done ? "Email verified" : "Verify your email"}</h1>
        {done ? <p role="status">{state?.institution ? "You can sign in after your institution is approved." : "You can now sign in once your account is active."}</p> : <>
          <p>Enter the code sent to your email and the password you registered with.</p>
          <form className="form" onSubmit={(event) => { event.preventDefault(); send("/auth/email/verify", Object.fromEntries(new FormData(event.currentTarget))); }}>
            <label>Email<input name="email" type="email" autoComplete="email" required value={email} onChange={(event) => setEmail(event.target.value)} /></label>
            <label>Password<input name="password" type="password" autoComplete="current-password" required /></label>
            <label>Verification code<input name="code" autoComplete="one-time-code" minLength={43} maxLength={43} required /></label>
            <button className="primary" disabled={pending}>Verify email</button>
          </form>
          <button className="quiet" disabled={pending || !email} onClick={() => send("/auth/email/request", { email })}>Request another code</button>
          <FormError message={error} />
          {message && <p role="status">{message}</p>}
        </>}
        <div className="access-links"><Link to="/login">Back to sign in</Link></div>
      </section></div>
    </main>
  );
}
