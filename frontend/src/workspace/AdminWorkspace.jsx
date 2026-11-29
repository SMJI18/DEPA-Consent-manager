import { useState } from "react";
import { AssetCatalog } from "./ConsentWorkspace";
import { errorMessage, submit } from "./session";
import { DateLabel, Feedback, FormError, PageHeading, Section, Status, Table, useResource } from "./shared";

function OrganizationReview() {
  const [filter, setFilter] = useState("pending");
  const [review, setReview] = useState(null);
  const [working, setWorking] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const organizations = useResource(`/admin/organizations?status=${filter}`);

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
      setNotice(action === "approve" ? "Institution approved." : "Application rejected.");
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setWorking(false);
    }
  }

  return (
    <Section title="Institution applications" action={
      <select aria-label="Application status" value={filter} onChange={(event) => { setFilter(event.target.value); setReview(null); }}>
        <option value="pending">Pending</option><option value="approved">Approved</option><option value="rejected">Rejected</option>
      </select>
    }>
      {notice && <p className="notice section-notice" role="status">{notice}</p>}
      {review && <form className="form inset" onSubmit={decide}>
        <h3>Review {review.name}</h3>
        <label>Review note <small>Optional</small><textarea name="note" rows="2" maxLength={1000} /></label>
        <FormError message={error} />
        <div className="actions">
          <button className="primary" name="action" value="approve" disabled={working}>Approve institution</button>
          <button className="danger" name="action" value="reject" disabled={working}>Reject application</button>
          <button type="button" className="quiet" disabled={working} onClick={() => setReview(null)}>Cancel</button>
        </div>
      </form>}
      <Feedback {...organizations} value={organizations.data} empty={`There are no ${filter} applications.`}>
        <Table headers={["Institution", "Email", "Status", "Submitted", "Action"]}>
          {organizations.data?.map((org) => <tr key={org.id}><td><strong>{org.name}</strong>{org.review_note && <small>{org.review_note}</small>}</td><td>{org.contact_email}</td><td><Status value={org.status} /></td><td><DateLabel value={org.created_at} /></td><td>{org.status === "pending" && <button className="quiet" onClick={() => { setReview(org); setError(""); }}>Review</button>}</td></tr>)}
        </Table>
      </Feedback>
    </Section>
  );
}

function Clients({ organizations }) {
  const clients = useResource("/clients");
  const [adding, setAdding] = useState(false);
  const [rotating, setRotating] = useState(null);
  const [credentials, setCredentials] = useState(null);
  const [working, setWorking] = useState(false);
  const [error, setError] = useState("");

  async function save(path, data) {
    setWorking(true);
    setError("");
    try {
      const result = await submit(path, data);
      setCredentials(result);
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
      {rotating && <div className="inset">
        <p>Rotate the secret for <strong>{rotating.name || rotating.client_id}</strong>? Existing credentials and tokens will stop working.</p>
        <div className="actions"><button className="danger" disabled={working} onClick={() => save(`/clients/${rotating.id}/rotate`)}>Rotate secret</button><button className="quiet" disabled={working} onClick={() => setRotating(null)}>Cancel</button></div>
      </div>}
      <Feedback {...clients} value={clients.data} empty="No API clients have been registered.">
        <Table headers={["Client", "Organization", "Status", "Action"]}>{clients.data?.map((client) => <tr key={client.id}><td><strong>{client.name || "API client"}</strong><small className="mono">{client.client_id}</small></td><td>{organizations.find((item) => item.id === client.organization_id)?.name || "—"}</td><td><Status value={client.status} /></td><td><button className="quiet" onClick={() => { setRotating(client); setError(""); }}>Rotate secret</button></td></tr>)}</Table>
      </Feedback>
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
