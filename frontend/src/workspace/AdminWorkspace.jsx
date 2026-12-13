import { useState } from "react";
import { AssetCatalog } from "./ConsentWorkspace";
import { errorMessage, submit } from "./session";
import { DateLabel, Feedback, FormError, PageControls, PageHeading, Section, Status, Table, useResource } from "./shared";

function OrganizationReview() {
  const [filter, setFilter] = useState("pending");
  const [offset, setOffset] = useState(0);
  const [review, setReview] = useState(null);
  const [working, setWorking] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const organizations = useResource(`/admin/organizations?status=${filter}&limit=30&offset=${offset}`);

  async function decide(event) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const action = event.nativeEvent.submitter.value;
    setWorking(true);
    setError("");
    try {
      await submit(`/admin/organizations/${review.id}/${action}`, { note: data.get("note") });
      organizations.refresh();
      setReview(null);
      setNotice({approve:"Institution approved.",reject:"Application rejected.",suspend:"Institution suspended.",resume:"Institution resumed."}[action]);
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setWorking(false);
    }
  }

  return (
    <Section title="Institution applications" action={
      <select aria-label="Application status" value={filter} onChange={(event) => { setFilter(event.target.value); setOffset(0); setReview(null); }}>
        <option value="pending">Pending</option><option value="approved">Approved</option><option value="suspended">Suspended</option><option value="rejected">Rejected</option>
      </select>
    }>
      {notice && <p className="notice section-notice" role="status">{notice}</p>}
      {review && <form className="form inset" onSubmit={decide}>
        <h3>Review {review.name}</h3>
        {review.status === "pending" && <label>Review note <small>Optional</small><textarea name="note" rows="2" maxLength={1000} /></label>}
        {review.status === "approved" && <p>Suspending blocks institution sign-in and access verification. Existing consent remains recorded.</p>}
        {review.status === "suspended" && <p>Resuming restores institution sign-in and eligible grants that are still valid.</p>}
        <FormError message={error} />
        <div className="actions">
          {review.status === "pending" && <><button className="primary" name="action" value="approve" disabled={working}>Approve institution</button>
          <button className="danger" name="action" value="reject" disabled={working}>Reject application</button></>}
          {review.status === "approved" && <button className="danger" name="action" value="suspend" disabled={working}>Suspend institution</button>}
          {review.status === "suspended" && <button name="action" value="resume" disabled={working}>Resume institution</button>}
          <button type="button" className="quiet" disabled={working} onClick={() => setReview(null)}>Cancel</button>
        </div>
      </form>}
      <Feedback {...organizations} value={organizations.data?.items} empty={`There are no ${filter} institutions.`}>
        <Table headers={["Institution", "Email", "Status", "Submitted", "Action"]}>
          {organizations.data?.items?.map((org) => <tr key={org.id}><td><strong>{org.name}</strong>{org.review_note && <small>{org.review_note}</small>}</td><td>{org.contact_email}</td><td><Status value={org.status} /></td><td><DateLabel value={org.created_at} /></td><td>{org.status !== "rejected" && <button className="quiet" onClick={() => { setReview(org); setError(""); }}>{org.status === "pending" ? "Review" : "Manage"}</button>}</td></tr>)}
        </Table>
      </Feedback>
      <PageControls offset={offset} more={organizations.data?.more} onChange={setOffset} />
    </Section>
  );
}

function Clients({ organizations }) {
  const [offset,setOffset] = useState(0);
  const [filter,setFilter] = useState("");
  const clients = useResource(`/clients?limit=30&offset=${offset}&status=${filter}`);
  const [adding, setAdding] = useState(false);
  const [rotating, setRotating] = useState(null);
  const [statusChange,setStatusChange] = useState(null);
  const [credentials, setCredentials] = useState(null);
  const [working, setWorking] = useState(false);
  const [error, setError] = useState("");

  async function save(path, data) {
    setWorking(true);
    setError("");
    try {
      const result = await submit(path, data);
      setCredentials(result?.client_secret ? result : null);
      setStatusChange(null);
      clients.refresh();
      setRotating(null);
      setAdding(false);
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setWorking(false);
    }
  }

  return (
    <Section title="API clients" action={<button className="quiet" onClick={() => setAdding(!adding)}>{adding ? "Cancel" : "Register client"}</button>}>
      {credentials && <div className="inset secret">
        <div className="actions"><strong>Client credentials</strong><button className="quiet" onClick={() => setCredentials(null)}>Dismiss</button></div>
        <p>Copy the secret now. It is shown once.</p>
        <label>Client ID<input readOnly value={credentials.client.client_id} onFocus={(event) => event.target.select()} /></label>
        <label>Client secret<input readOnly value={credentials.client_secret} onFocus={(event) => event.target.select()} /></label>
      </div>}
      {adding && <form className="form inset" onSubmit={(event) => { event.preventDefault(); save("/clients", Object.fromEntries(new FormData(event.currentTarget))); }}>
        <div className="form-grid">
          <label>Client name<input name="name" required maxLength={120} /></label>
          <label>Organization<select aria-label="Organization" name="organization_id" required defaultValue=""><option value="" disabled>Choose an organization</option>{organizations.map((item) => <option value={item.id} key={item.id}>{item.name}</option>)}</select></label>
        </div>
        <label>Description <small>Optional</small><input name="description" maxLength={240} /></label>
        <button className="primary" disabled={working || !organizations.length}>Create client</button>
      </form>}
      <FormError message={error} />
      <div className="table-tools"><label>Client status<select value={filter} onChange={(event) => {setFilter(event.target.value);setOffset(0);}}>
        <option value="">All clients</option><option value="active">Active</option><option value="suspended">Suspended</option><option value="revoked">Revoked</option>
      </select></label></div>
      {rotating && <div className="inset">
        <p>Rotate the secret for <strong>{rotating.name || rotating.client_id}</strong>? Existing credentials and tokens will stop working.</p>
        <div className="actions"><button className="danger" disabled={working} onClick={() => save(`/clients/${rotating.id}/rotate`)}>Confirm secret rotation</button><button className="quiet" disabled={working} onClick={() => setRotating(null)}>Cancel</button></div>
      </div>}
      {statusChange && <div className="inset">
        <p>Set {statusChange.client.name || statusChange.client.client_id} to <strong>{statusChange.status}</strong>? Current client tokens will stop working.</p>
        <div className="actions"><button className={statusChange.status === "revoked" ? "danger" : "primary"} disabled={working} onClick={() => save(`/clients/${statusChange.client.id}/status`,{ status:statusChange.status })}>Confirm status change</button><button className="quiet" disabled={working} onClick={() => setStatusChange(null)}>Cancel</button></div>
      </div>}
      <Feedback {...clients} value={clients.data?.items} empty="No API clients match this view.">
        <Table headers={["Client", "Organization", "Status", "Action"]}>{clients.data?.items?.map((client) => <tr key={client.id}><td><strong>{client.name || "API client"}</strong><small className="mono">{client.client_id}</small></td><td>{organizations.find((item) => item.id === client.organization_id)?.name || "—"}</td><td><Status value={client.status} /></td><td>{client.status !== "revoked" && <div className="actions">
          <button className="quiet" onClick={() => { setRotating(client); setStatusChange(null); setError(""); }}>Rotate secret</button>
          <button className="quiet" onClick={() => { setRotating(null); setStatusChange({ client,status:client.status === "active" ? "suspended" : "active" }); }}>{client.status === "active" ? "Suspend" : "Resume"}</button>
          <button className="quiet danger" onClick={() => { setRotating(null); setStatusChange({ client,status:"revoked" }); }}>Revoke client</button>
        </div>}</td></tr>)}</Table>
      </Feedback>
      <PageControls offset={offset} more={clients.data?.more} onChange={setOffset} />
    </Section>
  );
}

export default function AdminWorkspace() {
  const [view, setView] = useState("Applications");
  const approved = useResource("/admin/organizations?status=approved", 15000);

  return (
    <>
      <PageHeading title="Administration" description="Manage institution access, registered data fields, and API clients." />
      <nav className="tabs" aria-label="Administration sections">{["Applications", "Data catalog", "API clients"].map((item) => <button aria-pressed={view === item} key={item} onClick={() => { setView(item); approved.refresh(); }}>{item}</button>)}</nav>
      {approved.error && <FormError message={approved.error} />}
      {view === "Applications" && <OrganizationReview />}
      {view === "Data catalog" && <AssetCatalog admin organizations={approved.data || []} />}
      {view === "API clients" && <Clients organizations={approved.data || []} />}
    </>
  );
}
