import { useState } from "react";
import { Link, Navigate, useNavigate } from "react-router-dom";
import { LockKeyhole } from "./icons";
import { errorMessage, submit, useSession } from "./session";
import { FormError } from "./shared";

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
  const [notice, setNotice] = useState("");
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
        await signIn({ email: data.email, password: data.password });
        navigate("/dashboard", { replace: true });
      } else {
        if (data.password !== data.confirm_password) {
          setError("The passwords do not match.");
          return;
        }
        delete data.confirm_password;
        await submit("/organizations/signup", data);
        setNotice("Application submitted. You can sign in once your institution is approved.");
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
      <div className="access-panel">
        {notice ? (
          <section className="access-form"><h1>Application submitted</h1><p role="status">{notice}</p><Link className="button primary" to="/login">Back to sign in</Link></section>
        ) : (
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
              <label>Password<input name="password" type="password" autoComplete={mode === "login" ? "current-password" : "new-password"} required minLength={mode === "login" ? undefined : 12} maxLength={72} /></label>
              {mode === "signup" && <label>Confirm password<input name="confirm_password" type="password" autoComplete="new-password" required /></label>}
              {mode !== "login" && <small>Use at least 12 characters.</small>}
              <FormError message={error} />
              <button className="primary" disabled={pending}>{pending ? "Submitting…" : action}</button>
            </form>
            <div className="access-links">
              {mode !== "login" && <Link to="/login">Back to sign in</Link>}
              {mode === "login" && <><Link to="/register">Create a personal account</Link><Link to="/signup">Register an institution</Link></>}
            </div>
          </section>
        )}
      </div>
    </main>
  );
}
