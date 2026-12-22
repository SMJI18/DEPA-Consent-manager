import { Children, cloneElement, isValidElement, useCallback, useEffect, useState } from "react";
import { errorMessage, load } from "./session";

export function useResource(path, interval = 0) {
  const [state, setState] = useState({ path: null, data: null, error: "" });
  const [revision, setRevision] = useState(0);
  const refresh = useCallback(() => setRevision((value) => value + 1), []);

  useEffect(() => {
    const controller = new AbortController();
    let inFlight = false;
    async function fetchData() {
      if (inFlight) return;
      inFlight = true;
      try {
        const data = await load(path, controller.signal);
        if (!controller.signal.aborted) setState({ path, data, error: "" });
      } catch (error) {
        if (!controller.signal.aborted) setState({ path, data: null, error: errorMessage(error) });
      } finally {
        inFlight = false;
      }
    }

    fetchData();
    const refreshVisible = () => {
      if (document.visibilityState === "visible") fetchData();
    };
    const timer = interval ? window.setInterval(refreshVisible, interval) : null;
    if (interval) document.addEventListener("visibilitychange", refreshVisible);
    return () => {
      controller.abort();
      if (timer) window.clearInterval(timer);
      if (interval) document.removeEventListener("visibilitychange", refreshVisible);
    };
  }, [path, revision, interval]);

  return { ...state, loading: state.path !== path, refresh };
}

export function Section({ title, children, action }) {
  return (
    <section className="surface">
      <div className="section-heading"><h2>{title}</h2>{action}</div>
      {children}
    </section>
  );
}

export function Feedback({ error, value, loading, empty, children }) {
  if (loading) return <p className="state" role="status">Loading…</p>;
  if (error) return <p className="state error" role="alert">{error}</p>;
  if (!value?.length) return <p className="state">{empty}</p>;
  return children;
}

export function Status({ value }) {
  return <span className={`status status-${value.replaceAll(" ", "-")}`}>{value}</span>;
}

export function DateLabel({ value }) {
  if (!value) return <>—</>;
  return <time dateTime={value}>{new Intl.DateTimeFormat(undefined, { dateStyle: "medium" }).format(new Date(value))}</time>;
}

export function DateTimeLabel({ value }) {
  if (!value) return <>—</>;
  return <time dateTime={value}>{new Intl.DateTimeFormat(undefined, { dateStyle:"medium", timeStyle:"short" }).format(new Date(value))}</time>;
}

export function PageControls({ offset, limit = 30, more, onChange }) {
  if (!offset && !more) return null;
  return <div className="actions pagination" aria-label="Pagination">
    <button disabled={!offset} onClick={() => onChange(Math.max(0, offset - limit))}>Previous</button>
    <span>Page {Math.floor(offset / limit) + 1}</span>
    <button disabled={!more} onClick={() => onChange(offset + limit)}>Next</button>
  </div>;
}

export function Table({ headers, children }) {
  const rows = Children.map(children, (row) => {
    if (!isValidElement(row)) return row;
    return cloneElement(row, { role: "row" }, Children.map(row.props.children, (cell, index) =>
      isValidElement(cell) ? cloneElement(cell, { "data-label": headers[index], role: "cell" }) : cell
    ));
  });
  return (
    <div className="table-scroll">
      <table role="table" aria-label={headers[0] + " table"}>
        <thead role="rowgroup"><tr role="row">{headers.map((header) => <th role="columnheader" scope="col" key={header}>{header}</th>)}</tr></thead>
        <tbody role="rowgroup">{rows}</tbody>
      </table>
    </div>
  );
}

export function PageHeading({ title, description, action }) {
  return <header className="page-heading"><div><h1>{title}</h1><p>{description}</p></div>{action}</header>;
}

export function FormError({ message }) {
  return message ? <p className="form-error" role="alert">{message}</p> : null;
}

export function PasswordField({ label = "Password", name = "password", current = false, placeholder }) {
  const [visible, setVisible] = useState(false);
  return <div className="password-field">
    <label>{label}<input name={name} placeholder={placeholder} type={visible ? "text" : "password"} required minLength={current ? undefined : 12}
      maxLength={72} autoComplete={current ? "current-password" : "new-password"} /></label>
    <button type="button" className="quiet" aria-label={`${visible ? "Hide" : "Show"} ${label.toLowerCase()}`} onClick={() => setVisible(!visible)}>{visible ? "Hide" : "Show"}</button>
  </div>;
}

export function CopyValue({ value, label }) {
  const [status,setStatus] = useState("");
  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
      setStatus("Copied");
    } catch {
      setStatus("Select and copy the text");
    }
  }
  return <span className="copy-value"><code>{value}</code><button type="button" className="quiet" onClick={copy} aria-label={`Copy ${label}`}>Copy</button>
    {status && <small role="status">{status}</small>}</span>;
}

export function ResendCode({ disabled, onClick, requestedAt = 0 }) {
  const [now,setNow] = useState(Date.now);
  const remaining = Math.min(60, Math.ceil((requestedAt + 60000 - now) / 1000));
  const waiting = remaining > 0;
  useEffect(() => {
    if (!waiting) return;
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, [waiting]);
  return <button type="button" className="quiet" disabled={disabled || waiting} onClick={onClick}>
    {waiting ? `Request another code in ${remaining}s` : "Request another code"}
  </button>;
}
