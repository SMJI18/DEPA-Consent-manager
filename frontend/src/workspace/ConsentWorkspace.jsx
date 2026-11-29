import { useState } from "react";
import { Link } from "react-router-dom";
import { Plus } from "./icons";
import { errorMessage, submit, useSession } from "./session";
import { DateLabel, Feedback, FormError, PageHeading, Section, Status, Table, useResource } from "./shared";

function AssetForm({ path, organizations, afterSave }) {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");

  async function save(event) {
    event.preventDefault();
    const form = event.currentTarget;
    const data = Object.fromEntries(new FormData(form));
    setError("");
    setPending(true);
    try {
      await submit(path, { ...data, sensitivity_level: Number(data.sensitivity_level) });
      form.reset();
      afterSave();
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setPending(false);
    }
  }

  return (
    <form className="form inset" onSubmit={save}>
      {organizations && <label>Organization<select aria-label="Organization" name="org_id" required defaultValue=""><option value="" disabled>Choose an organization</option>{organizations.map((org) => <option key={org.id} value={org.id}>{org.name}</option>)}</select></label>}
      <div className="form-grid">
        <label>Field key<input name="asset_key" placeholder="e.g. profile.name" required maxLength={120} /></label>
        <label>Sensitivity<select name="sensitivity_level"><option value="1">Low</option><option value="2">Moderate</option><option value="3">High</option></select></label>
      </div>
      <label>Description<input name="description" required maxLength={240} /></label>
      <FormError message={error} />
      <button className="primary" disabled={pending || organizations?.length === 0}>{pending ? "Saving…" : "Save data field"}</button>
    </form>
  );
}

export function AssetCatalog({ admin = false, organizations }) {
  const path = admin ? "/admin/assets" : "/organization/assets";
  const items = useResource(path);
  const [adding, setAdding] = useState(false);
  return (
    <Section title="Data catalog" action={<button className="quiet" onClick={() => setAdding(!adding)}>{adding ? "Cancel" : "Add data field"}</button>}>
      {adding && <AssetForm path={path} organizations={organizations} afterSave={() => { setAdding(false); items.refresh(); }} />}
      <Feedback {...items} value={items.data} empty="No data fields have been added.">
        <Table headers={["Field key", "Description", "Sensitivity"]}>
          {items.data?.map((asset) => <tr key={asset.id}><td className="mono">{asset.asset_key}</td><td>{asset.description}</td><td>{["", "Low", "Moderate", "High"][asset.sensitivity_level] || asset.sensitivity_level}</td></tr>)}
        </Table>
      </Feedback>
    </Section>
  );
}

function RequestForm({ onSaved, onCancel }) {
  const catalog = useResource("/organization/assets");
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");

  async function handleSubmit(event) {
    event.preventDefault();
    const fields = new FormData(event.currentTarget);
    const assetKeys = fields.getAll("asset");
    if (assetKeys.length === 0) {
      setError("Select at least one data field.");
      return;
    }
    setPending(true);
    setError("");
    try {
      await submit("/consent-requests", {
        recipient_email: fields.get("recipient").trim(),
        purposes: [fields.get("purpose").trim()],
        asset_keys: assetKeys,
        actions: ["read"],
        request_message: fields.get("message").trim(),
        expires_at: new Date(Date.now() + Number(fields.get("days")) * 86400000).toISOString(),
      });
      onSaved();
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setPending(false);
    }
  }

  return (
    <Section title="New consent request">
      <form className="form inset" onSubmit={handleSubmit}>
        <div className="form-grid">
          <label>Recipient email<input name="recipient" type="email" required /></label>
          <label>Purpose<input name="purpose" required maxLength={120} /></label>
        </div>
        <fieldset><legend>Data fields</legend>
          <Feedback {...catalog} value={catalog.data} empty="Add a data field to your catalog before sending a request.">
            <div className="field-options">{catalog.data?.map((asset) =>
              <label className="check" key={asset.id}><input type="checkbox" name="asset" value={asset.asset_key} /><span>{asset.description || asset.asset_key}<small>{asset.asset_key}</small></span></label>
            )}</div>
          </Feedback>
        </fieldset>
        <label>Access duration<select name="days" defaultValue="7"><option value="1">1 day</option><option value="7">7 days</option><option value="30">30 days</option><option value="90">90 days</option></select></label>
        <label>Message <small>Optional</small><textarea name="message" rows="3" maxLength={1000} /></label>
        <FormError message={error} />
        <div className="actions"><button className="primary" disabled={pending || !catalog.data?.length}>{pending ? "Sending…" : "Send request"}</button><button type="button" onClick={onCancel} disabled={pending}>Cancel</button></div>
      </form>
    </Section>
  );
}

function Decision({ request, onSaved, onCancel }) {
  const [fields, setFields] = useState(request.asset_keys);
  const [response, setResponse] = useState("");
  const [error, setError] = useState("");
  const [pending, setPending] = useState(false);

  async function decide(action) {
    setPending(true);
    setError("");
    try {
      await submit(`/consent-requests/${request.id}/${action}`, action === "approve" ? { approved_fields: fields } : { response_message: response.trim() });
      onSaved(action);
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setPending(false);
    }
  }

  return (
    <Section title={request.purposes.join(", ")} action={<button className="quiet" onClick={onCancel} disabled={pending}>Close review</button>}>
      <div className="form inset">
        <p><strong>{request.requester_name || "Requesting organization"}</strong> is requesting {request.actions.join(", ")} access until <DateLabel value={request.expires_at} />.</p>
        {request.request_message && <p className="request-note">{request.request_message}</p>}
        <fieldset>
          <legend>Fields you agree to share</legend>
          <div className="field-options">{request.asset_keys.map((field) =>
            <label className="check mono" key={field}><input type="checkbox" checked={fields.includes(field)} onChange={(event) => setFields(event.target.checked ? [...fields, field] : fields.filter((value) => value !== field))} />{field}</label>
          )}</div>
        </fieldset>
        <label>Reason for rejecting <small>Optional</small><textarea rows="2" maxLength={1000} value={response} onChange={(event) => setResponse(event.target.value)} /></label>
        <FormError message={error} />
        <div className="actions"><button className="primary" disabled={pending || !fields.length} onClick={() => decide("approve")}>Approve selected fields</button><button className="danger" disabled={pending} onClick={() => decide("reject")}>Reject request</button></div>
      </div>
    </Section>
  );
}

function RequestsTable({ items, incoming, onReview }) {
  return (
    <Section title={incoming ? "Consent requests" : "Sent requests"} action={<button className="quiet" onClick={items.refresh}>Refresh</button>}>
      <Feedback {...items} value={items.data?.requests} empty={incoming ? "You haven’t received any consent requests." : "Your institution hasn’t sent any requests."}>
        <Table headers={[incoming ? "Organization" : "Recipient", "Purpose and fields", "Status", "Expires", ...(incoming ? ["Action"] : [])]}>
          {items.data?.requests.map((request) => (
            <tr key={request.id}>
              <td><strong>{(incoming ? request.requester_name : request.recipient_name) || "—"}</strong></td>
              <td><strong>{request.purposes.join(", ")}</strong><small>{request.asset_keys.join(", ")}</small>{request.response_message && <small>{request.response_message}</small>}</td>
              <td><Status value={request.status} />{!incoming && request.status === "approved" && <small>{request.active_fields} active {request.active_fields === 1 ? "field" : "fields"}</small>}</td>
              <td><DateLabel value={request.expires_at} /></td>
              {incoming && <td>{request.status === "pending" && <button className="quiet" onClick={() => onReview(request)}>Review</button>}</td>}
            </tr>
          ))}
        </Table>
      </Feedback>
    </Section>
  );
}

function GrantsTable({ grants, afterRevoke }) {
  const [confirm, setConfirm] = useState("");
  const [working, setWorking] = useState(false);
  const [error, setError] = useState("");

  async function revoke(id) {
    setWorking(true);
    setError("");
    try {
      await submit(`/users/me/grants/${id}/revoke`);
      grants.refresh();
      afterRevoke();
      setConfirm("");
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setWorking(false);
    }
  }

  return (
    <Section title="Access granted">
      <FormError message={error} />
      <Feedback {...grants} value={grants.data} empty="Approved data fields will appear here.">
        <Table headers={["Organization", "Data field", "Purpose", "Status", "Expires", "Action"]}>
          {grants.data?.map((grant) => {
            const status = grant.status === "active" && grant.valid_to && new Date(grant.valid_to) <= new Date() ? "expired" : grant.status;
            return <tr key={grant.id}><td>{grant.requester_name || "—"}</td><td className="mono">{grant.scope}</td><td>{grant.purpose}</td><td><Status value={status} /></td><td><DateLabel value={grant.valid_to} /></td><td>{status === "active" && (confirm === grant.id ? <div className="actions"><button className="danger" disabled={working} onClick={() => revoke(grant.id)}>Confirm</button><button className="quiet" disabled={working} onClick={() => setConfirm("")}>Cancel</button></div> : <button className="quiet" onClick={() => setConfirm(grant.id)}>Revoke</button>)}</td></tr>;
          })}
        </Table>
      </Feedback>
    </Section>
  );
}

function PurposeConsents({ consents }) {
  const [confirm, setConfirm] = useState("");
  const [working, setWorking] = useState(false);
  const [error, setError] = useState("");
  if (!consents.error && !consents.data?.length) return null;

  async function revoke(id) {
    setWorking(true);
    setError("");
    try {
      await submit(`/consents/${id}/revoke`);
      setConfirm("");
      consents.refresh();
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setWorking(false);
    }
  }

  return (
    <Section title="Purpose and vendor consents">
      <FormError message={error} />
      <Feedback {...consents} value={consents.data} empty="There are no purpose and vendor consents.">
        <Table headers={["Purposes", "Vendors", "Status", "Recorded", "Action"]}>
          {consents.data?.map((consent) => (
            <tr key={consent.id}>
              <td>{consent.purposes?.join(", ") || "—"}</td><td>{consent.vendors?.join(", ") || "—"}</td>
              <td><Status value={consent.status} /></td><td><DateLabel value={consent.created_at} /></td>
              <td>{consent.status === "granted" && (confirm === consent.id ?
                <div className="actions"><button className="danger" disabled={working} onClick={() => revoke(consent.id)}>Confirm</button><button className="quiet" disabled={working} onClick={() => setConfirm("")}>Cancel</button></div> :
                <button className="quiet" onClick={() => setConfirm(consent.id)}>Revoke</button>)}</td>
            </tr>
          ))}
        </Table>
      </Feedback>
    </Section>
  );
}

function MetricStrip({ metrics }) {
  return <dl className="metrics">{metrics.map(([label, value]) => <div key={label}><dt>{label}</dt><dd>{value ?? "—"}</dd></div>)}</dl>;
}

function Personal({ user }) {
  const requests = useResource(`/consent-requests/user/${user.id}`, 15000);
  const grants = useResource("/users/me/grants", 15000);
  const consents = useResource(`/users/${user.id}/consents`);
  const [review, setReview] = useState(null);
  const [notice, setNotice] = useState("");
  const pending = requests.data?.requests.filter((item) => item.status === "pending").length;
  const active = grants.data?.filter((grant) => grant.status === "active" && (!grant.valid_to || new Date(grant.valid_to) > new Date())).length;

  function saved(action) {
    setReview(null);
    requests.refresh();
    grants.refresh();
    setNotice(action === "approve" ? "Consent approved." : "Request rejected.");
  }

  return (
    <>
      <PageHeading title="Consent overview" description="Review who is requesting access to your data and manage the fields you’ve shared." />
      <MetricStrip metrics={[["Pending requests", pending], ["Active grants", active], ["Requests received", requests.data?.count]]} />
      {notice && <p className="notice" role="status">{notice}</p>}
      {review && <Decision key={review.id} request={review} onSaved={saved} onCancel={() => setReview(null)} />}
      <RequestsTable items={requests} incoming onReview={setReview} />
      <GrantsTable grants={grants} afterRevoke={() => setNotice("Access revoked.")} />
      <PurposeConsents consents={consents} />
    </>
  );
}

function Institution({ expanded }) {
  const requests = useResource("/consent-requests/requester", 15000);
  const [creating, setCreating] = useState(false);
  const [notice, setNotice] = useState("");
  const records = requests.data?.requests;
  const count = (status) => records?.filter((record) => record.status === status).length;

  return (
    <>
      <PageHeading title={expanded ? "Consent requests" : "Institution overview"} description="Request access to specific data fields and track each recipient’s decision." action={expanded ? <button className="primary" onClick={() => setCreating(!creating)}><Plus fontSize="small" /> New request</button> : <Link className="button primary" to="/institution">Manage requests</Link>} />
      {!expanded && <MetricStrip metrics={[["Awaiting review", count("pending")], ["Approved", count("approved")], ["Requests sent", records?.length]]} />}
      {notice && <p className="notice" role="status">{notice}</p>}
      {creating && <RequestForm onCancel={() => setCreating(false)} onSaved={() => { setCreating(false); requests.refresh(); setNotice("Consent request sent."); }} />}
      <RequestsTable items={requests} />
      {expanded && <AssetCatalog />}
    </>
  );
}

function SystemOverview() {
  const organizations = useResource("/admin/organizations?status=pending");
  const requests = useResource("/admin/consent-requests/pending");
  const clients = useResource("/clients");
  return (
    <>
      <PageHeading title="System overview" description="Review institution applications, manage data catalogs, and register client applications." action={<Link className="button primary" to="/admin">Open administration</Link>} />
      <MetricStrip metrics={[["Applications to review", organizations.data?.length], ["Pending consent requests", requests.data?.count], ["API clients", clients.data?.length]]} />
      <Section title="Pending applications">
        <Feedback {...organizations} value={organizations.data} empty="There are no pending applications.">
          <Table headers={["Institution", "Contact email", "Submitted"]}>{organizations.data?.map((org) => <tr key={org.id}><td>{org.name}</td><td>{org.contact_email}</td><td><DateLabel value={org.created_at} /></td></tr>)}</Table>
        </Feedback>
      </Section>
    </>
  );
}

export default function ConsentWorkspace({ institution }) {
  const { user } = useSession();
  if (user.user_type === "system_admin") return <SystemOverview />;
  if (user.user_type === "institution_admin") return <Institution key={Boolean(institution)} expanded={institution} />;
  return <Personal user={user} />;
}
