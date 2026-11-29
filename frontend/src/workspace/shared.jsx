import { Children, cloneElement, isValidElement, useCallback, useEffect, useState } from "react";
import { errorMessage, load } from "./session";

export function useResource(path, interval = 0) {
  const [state, setState] = useState({ path: null, data: null, error: "" });
  const [revision, setRevision] = useState(0);
  const refresh = useCallback(() => setRevision((value) => value + 1), []);

  useEffect(() => {
    let current = true;
    async function fetchData() {
      try {
        const data = await load(path);
        if (current) setState({ path, data, error: "" });
      } catch (error) {
        if (current) setState({ path, data: null, error: errorMessage(error) });
      }
    }

    fetchData();
    const timer = interval ? window.setInterval(() => {
      if (document.visibilityState === "visible") fetchData();
    }, interval) : null;
    return () => {
      current = false;
      if (timer) window.clearInterval(timer);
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
  return <span className={`status status-${value}`}>{value}</span>;
}

export function DateLabel({ value }) {
  if (!value) return <>—</>;
  return <time dateTime={value}>{new Intl.DateTimeFormat(undefined, { dateStyle: "medium" }).format(new Date(value))}</time>;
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
