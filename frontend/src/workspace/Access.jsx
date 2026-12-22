import { useState } from "react";
import { Link, Navigate, useLocation, useNavigate } from "react-router-dom";
import AccessLayout, { Glyph } from "./AccessLayout";
import { errorMessage, submit, useSession } from "./session";
import { FormError, PasswordField, ResendCode } from "./shared";

const forms = {
  login: ["Sign in", "Manage consent requests and review who can access your data.", "Sign in"],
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
        navigate("/verify-email", { state: { requestedAt: Date.now(), email: data.email } });
      } else {
        if (data.password !== data.confirm_password) {
          setError("The passwords do not match.");
          return;
        }
        delete data.confirm_password;
        await submit("/organizations/signup", data);
        navigate("/verify-email", { state: { requestedAt: Date.now(), email: data.admin_email, institution: true } });
      }
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setPending(false);
    }
  }

  if (!checking && user) return <Navigate to="/dashboard" replace />;

  return (
    <AccessLayout login={mode === "login"}>
      {mode === "login" ? <h2 className="visually-hidden">{title}</h2> : <><h1>{title}</h1><p>{description}</p></>}
      <form className="form" onSubmit={handleSubmit}>
        {mode === "signup" && (
          <>
            <label>Institution name<input name="organization_name" required maxLength={120} /></label>
            <label>Institution email<input name="contact_email" type="email" required /></label>
            <label>Administrator name<input name="admin_name" autoComplete="name" required maxLength={120} /></label>
          </>
        )}
        {mode === "register" && <label>Full name<input name="full_name" autoComplete="name" required maxLength={120} /></label>}
        <label>{mode === "signup" ? "Administrator email" : "Email"}<input name={mode === "signup" ? "admin_email" : "email"} type="email" autoComplete="username" placeholder={mode === "login" ? "Email address" : undefined} required /></label>
        <PasswordField current={mode === "login"} placeholder={mode === "login" ? "Password" : undefined} />
        {mode === "signup" && <label>Confirm password<input name="confirm_password" type="password" autoComplete="new-password" required /></label>}
        {mode !== "login" && <small>Use at least 12 characters.</small>}
        <FormError message={error} />
        <div className="form-actions">
          <button className="pill primary" disabled={pending}>{pending ? "Submitting…" : action} <Glyph name="arrow" /></button>
        </div>
      </form>
      <div className="access-links">
        {mode !== "login" && <Link to="/login">Back to sign in</Link>}
        {mode === "login" && <><Link to="/recover">Forgot your password?</Link><Link to="/verify-email">Verify your email</Link><Link to="/signup">Register an institution</Link></>}
      </div>
    </AccessLayout>
  );
}

export function VerifyEmail() {
  const { state } = useLocation();
  const [lastRequest,setLastRequest] = useState(state);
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
      else {
        setLastRequest({email:data.email,requestedAt:Date.now()});
        setMessage("If this account needs verification, check your email for the latest code.");
      }
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setPending(false);
    }
  }

  return (
    <AccessLayout>
      <h1>{done ? "Email verified" : "Verify your email"}</h1>
      {done ? <p role="status">{state?.institution ? "You can sign in after your institution is approved." : "You can now sign in once your account is active."}</p> : <>
        <p>Enter the code sent to your email and the password you registered with.</p>
        <form className="form" onSubmit={(event) => { event.preventDefault(); send("/auth/email/verify", Object.fromEntries(new FormData(event.currentTarget))); }}>
          <label>Email<input name="email" type="email" autoComplete="email" required value={email} onChange={(event) => setEmail(event.target.value)} /></label>
          <label>Password<input name="password" type="password" autoComplete="current-password" required /></label>
          <label>Verification code<input name="code" autoComplete="one-time-code" minLength={43} maxLength={43} required /></label>
          <button className="primary" disabled={pending}>Verify email</button>
        </form>
        <ResendCode disabled={pending || !email} requestedAt={lastRequest?.email === email ? lastRequest.requestedAt : 0}
          onClick={() => send("/auth/email/request", { email })} />
        <FormError message={error} />
        {message && <p role="status">{message}</p>}
      </>}
      <div className="access-links"><Link to="/login">Back to sign in</Link></div>
    </AccessLayout>
  );
}
