import { useEffect, useRef, useState } from "react";
import { Link, useLocation } from "react-router-dom";
import { Plus } from "./icons";
import { fieldLabel, grantLabel, readableLabel } from "./display.mjs";
import { errorMessage, submit, useSession } from "./session";
import { DateLabel, DateTimeLabel, Feedback, FormError, PageControls, PageHeading, Section, Status, Table, useResource } from "./shared";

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

function RequestForm({ onSaved, onCancel, renewal }) {
  const catalog = useResource("/organization/assets");
  const templates = useResource("/organization/templates");
  const [templateID,setTemplateID] = useState("");
  const [fields,setFields] = useState(renewal?.asset_keys || []);
  const [preview,setPreview] = useState(null);
  const draftVersion = useRef(0);
  const matchingTemplates = templates.data?.filter((template) => template.attributes?.length &&
    template.attributes.every((key) => catalog.data?.some((asset) => asset.asset_key === key))) || [];
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");

  async function handleSubmit(event) {
    event.preventDefault();
    const version = draftVersion.current;
    const form = new FormData(event.currentTarget);
    const assetKeys = form.getAll("asset");
    const actions = form.getAll("operation");
    if (assetKeys.length === 0 || actions.length === 0) {
      setError("Select at least one data field and operation.");
      return;
    }
    setPending(true);
    setError("");
    try {
      const payload = preview?.payload || {
        ...(renewal ? { user_id: renewal.user_id, renewal_of: renewal.id } : { recipient_email: form.get("recipient").trim() }),
        purposes: [form.get("purpose").trim()],
        asset_keys: assetKeys,
        ...(templateID && { template_id: templateID }),
        actions,
        validity_days: Number(form.get("days")),
        request_message: form.get("message").trim(),
        expires_at: new Date(Date.now() + Number(form.get("deadline")) * 86400000).toISOString(),
      };
      if (preview) {
        await submit("/consent-requests", payload);
        onSaved();
      } else {
        const result = await submit("/consent-requests/preview", payload);
        if (version === draftVersion.current) setPreview({ ...result, payload });
      }
    } catch (failure) {
      if (preview || version === draftVersion.current) setError(errorMessage(failure));
    } finally {
      setPending(false);
    }
  }

  return (
    <Section title={renewal ? "Request consent renewal" : "New consent request"}>
      <form className="form inset" onSubmit={handleSubmit} onChange={() => {
        draftVersion.current += 1;
        setPreview(null);
      }}>
        <div className="form-grid">
          {renewal ? <p><strong>Recipient</strong> {renewal.recipient_name}</p> : <label>Recipient email<input name="recipient" type="email" required /></label>}
          <label>Purpose<input name="purpose" defaultValue={renewal?.purposes.join(", ")} required maxLength={120} /></label>
        </div>
        {matchingTemplates.length > 0 && <label>Template <small>Optional</small><select value={templateID} onChange={(event) => {
          const chosen = matchingTemplates.find((template) => template.id === event.target.value);
          setTemplateID(event.target.value);
          if (chosen) setFields(chosen.attributes);
        }}><option value="">Choose fields manually</option>{matchingTemplates.map((item) => <option value={item.id} key={item.id}>{item.name}</option>)}</select></label>}
        <fieldset><legend>Data fields</legend>
          <Feedback {...catalog} value={catalog.data} empty="Add a data field to your catalog before sending a request.">
            <div className="field-options">{catalog.data?.map((asset) =>
              <label className="check" key={asset.id}><input type="checkbox" name="asset" value={asset.asset_key} checked={fields.includes(asset.asset_key)} onChange={(event) => setFields(event.target.checked ? [...fields,asset.asset_key] : fields.filter((key) => key !== asset.asset_key))} /><span>{fieldLabel(asset.asset_key,asset.description)}<small>{asset.asset_key}{asset.sensitivity_level >= 3 && " · High sensitivity"}</small></span></label>
            )}</div>
          </Feedback>
        </fieldset>
        <fieldset><legend>Requested operations</legend><div className="field-options">
          {["read","write","share"].map((op) => <label className="check" key={op}><input name="operation" type="checkbox" value={op} defaultChecked={renewal ? renewal.actions.includes(op) : op === "read"} />{op}</label>)}
        </div></fieldset>
        <label>Review deadline in days<input type="number" name="deadline" min="1" max="90" defaultValue="7" required /></label>
        <label>Access duration after approval<select name="days" defaultValue="7"><option value="1">1 day</option><option value="7">7 days</option><option value="30">30 days</option><option value="90">90 days</option></select></label>
        <label>Message <small>Optional</small><textarea name="message" rows="3" maxLength={1000} /></label>
        <FormError message={error} />
        {preview && <aside className="request-preview">
          <h3>Recipient preview</h3>
          <p>{preview.recipient} will see {preview.request.asset_keys.length} requested fields for {preview.request.validity_days} days of {preview.request.actions.map(readableLabel).join(", ").toLowerCase()} access.</p>
          <p><strong>Review deadline</strong> <DateTimeLabel value={preview.payload.expires_at} /></p>
          <p><strong>Purpose</strong> {preview.request.purposes.map(readableLabel).join(", ")}</p>
          <ul>{preview.request.asset_keys.map((field) => {
            const metadata = preview.request.attributes.field_details[field];
            return <li key={field}>{fieldLabel(field, metadata.label)}{metadata.sensitive && " · High sensitivity"}</li>;
          })}</ul>
          <small>{preview.policy}</small>
        </aside>}
        <div className="actions"><button className="primary" disabled={pending || !catalog.data?.length}>{pending ? "Working…" : preview ? "Send request" : "Preview request"}</button><button type="button" onClick={onCancel} disabled={pending}>Cancel</button></div>
      </form>
    </Section>
  );
}

export function Decision({ request, onSaved, onCancel }) {
  const [fields, setFields] = useState([]);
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
    <Section title={request.purposes.map(readableLabel).join(", ")} action={onCancel && <button className="quiet" onClick={onCancel} disabled={pending}>Close review</button>}>
      <div className="form inset">
        <p><strong>{request.requester_name || "Requesting organization"}</strong> is requesting {request.actions.join(", ")} access {request.validity_days ? `for ${request.validity_days} days from approval` : <>until <DateLabel value={request.expires_at} /></>}. Review by <DateLabel value={request.expires_at} />.</p>
        {request.attributes?.template_name && <p>Template <strong>{request.attributes.template_name}</strong></p>}
        {request.request_message && <p className="request-note">{request.request_message}</p>}
        <fieldset>
          <legend>Fields you agree to share</legend>
          <div className="field-options">{request.asset_keys.map((field) => {
            const metadata = request.attributes?.field_details?.[field];
            return <label className="check" key={field}><input type="checkbox" checked={fields.includes(field)} onChange={(event) => setFields(event.target.checked ? [...fields, field] : fields.filter((value) => value !== field))} />
              <span>{fieldLabel(field, metadata?.label)}<small className="mono">{field}{metadata?.sensitive && " · High sensitivity"}</small></span></label>;
          })}</div>
        </fieldset>
        <p aria-live="polite">{fields.length} of {request.asset_keys.length} fields selected. You can suspend or revoke access from your consent overview.</p>
        <label>Reason for rejecting <small>Optional</small><textarea rows="2" maxLength={1000} value={response} onChange={(event) => setResponse(event.target.value)} /></label>
        <FormError message={error} />
        <div className="actions"><button disabled={pending || !fields.length} onClick={() => decide("approve")}>Approve selected fields</button><button className="danger" disabled={pending} onClick={() => decide("reject")}>Reject request</button></div>
      </div>
    </Section>
  );
}

function useRequests(path) {
  const [filter,setFilter] = useState("");
  const [search,setSearch] = useState("");
  const [offset,setOffset] = useState(0);
  const items = useResource(`${path}?limit=30&offset=${offset}&status=${filter}&search=${encodeURIComponent(search)}`, 15000);
  return { ...items, filter, search, offset, setOffset,
    updateFilter(value) { setFilter(value); setOffset(0); }, updateSearch(value) { setSearch(value); setOffset(0); } };
}

function RequestsTable({ items, incoming, onReview, onRenew }) {
  const requests = items.data?.requests;
  return (
    <Section title={incoming ? "Consent requests" : "Sent requests"} action={<button className="quiet" onClick={items.refresh}>Refresh</button>}>
      <div className="table-tools"><label>Search requests<input value={items.search} maxLength={150} onChange={(event) => items.updateSearch(event.target.value)} /></label>
        <label>Status<select value={items.filter} onChange={(event) => items.updateFilter(event.target.value)}>
          <option value="">All</option>{["pending","approved","rejected","expired"].map((status) => <option key={status} value={status}>{readableLabel(status)}</option>)}</select></label></div>
      <Feedback {...items} value={requests} empty="No requests match this view.">
        <Table headers={[incoming ? "Organization" : "Recipient", "Purpose and fields", "Status", "Review deadline", "Action"]}>
          {requests?.map((request) => (
            <tr key={request.id}>
              <td><strong>{(incoming ? request.requester_name : request.recipient_name) || "—"}</strong></td>
              <td><strong>{request.purposes.map(readableLabel).join(", ")}</strong><small>{request.asset_keys.map((field) => fieldLabel(field,request.attributes?.field_details?.[field]?.label)).join(", ")}</small>{request.response_message && <small>{request.response_message}</small>}</td>
              <td><Status value={request.status} />{!incoming && request.status === "approved" && <small>{request.active_fields} active {request.active_fields === 1 ? "field" : "fields"}</small>}</td>
              <td><DateLabel value={request.expires_at} /></td>
              <td><div className="actions">
                {incoming && request.status === "pending" ? <button className="quiet" onClick={() => onReview(request)}>Review</button> : <Link to={`/requests/${request.id}`}>View</Link>}
                {request.status === "approved" && <Link to={`/receipts/${request.id}`}>Receipt</Link>}
                {!incoming && request.status === "approved" && <button className="quiet" onClick={() => onRenew(request)}>Request renewal</button>}
              </div></td>
            </tr>
          ))}
        </Table>
      </Feedback>
      <PageControls offset={items.offset} more={items.data?.more} onChange={items.setOffset} />
    </Section>
  );
}

function GrantsTable({ grants, afterChange, offset, onPage }) {
  const { hash } = useLocation();
  useEffect(() => {
    if (hash.startsWith("#grant-")) document.getElementById(hash.slice(1))?.scrollIntoView({ block:"center" });
  },[hash,grants.data]);
  const [confirm, setConfirm] = useState("");
  const [working, setWorking] = useState(false);
  const [error, setError] = useState("");

  async function changeGrant(id, action) {
    setWorking(true);
    setError("");
    try {
      await submit(`/users/me/grants/${id}/${action}`);
      grants.refresh();
      afterChange(action);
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
      <Feedback {...grants} value={grants.data?.items} empty="Approved data fields will appear here.">
        <Table headers={["Organization", "Data field", "Purpose", "Status", "Expires", "Action"]}>
          {grants.data?.items?.map((grant) => {
            const status = grant.lifecycle_status || grant.status;
            return <tr id={`grant-${grant.id}`} key={grant.id}><td>{grant.requester_name || "—"}</td><td>{fieldLabel(grant.scope)}<small className="mono">{grant.scope}</small></td><td>{readableLabel(grant.purpose)}<small>{Object.keys(grant.allowed_actions || {}).map(readableLabel).join(", ")}</small></td><td><Status value={grantLabel(grant.status,grant.valid_to)} /></td><td><DateLabel value={grant.valid_to} /></td><td><div className="actions">
              {grant.request_id && <Link to={`/receipts/${grant.request_id}`}>Receipt</Link>}
              {status === "active" && <button className="quiet" disabled={working} onClick={() => changeGrant(grant.id,"suspend")}>Suspend</button>}
              {status === "suspended" && <button className="quiet" disabled={working} onClick={() => changeGrant(grant.id,"resume")}>Resume</button>}
              {["active","suspended"].includes(status) && (confirm === grant.id ?
                <><button className="danger" disabled={working} onClick={() => changeGrant(grant.id,"revoke")}>Confirm revoke</button><button className="quiet" disabled={working} onClick={() => setConfirm("")}>Cancel</button></> :
                <button className="quiet" disabled={working} onClick={() => setConfirm(grant.id)}>Revoke</button>)}
            </div></td></tr>;
          })}
        </Table>
      </Feedback>
      <PageControls offset={offset} more={grants.data?.more} onChange={onPage} />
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
  const requests = useRequests(`/consent-requests/user/${user.id}`);
  const [grantOffset,setGrantOffset] = useState(0);
  const grants = useResource(`/users/me/grants?limit=30&offset=${grantOffset}`, 15000);
  const consents = useResource(`/users/${user.id}/consents`);
  const [review, setReview] = useState(null);
  const [notice, setNotice] = useState("");
  const pending = requests.data?.counts?.pending;
  const active = grants.data?.active;

  function saved(action) {
    setReview(null);
    requests.refresh();
    grants.refresh();
    setNotice(action === "approve" ? "Consent approved." : "Request rejected.");
  }

  return (
    <>
      <PageHeading title="Consent overview" description="Review who is requesting access to your data and manage the fields you’ve shared." />
      <MetricStrip metrics={[["Pending requests", pending], ["Active grants", active], ["Requests received", requests.data?.counts.total]]} />
      {notice && <p className="notice" role="status">{notice}</p>}
      {review && <Decision key={review.id} request={review} onSaved={saved} onCancel={() => setReview(null)} />}
      <RequestsTable items={requests} incoming onReview={setReview} />
      <GrantsTable grants={grants} offset={grantOffset} onPage={setGrantOffset} afterChange={(action) => { requests.refresh(); setNotice({ revoke:"Access revoked.", suspend:"Access suspended.", resume:"Access resumed." }[action]); }} />
      <PurposeConsents consents={consents} />
    </>
  );
}

function Institution({ expanded }) {
  const requests = useRequests("/consent-requests/requester");
  const [creating, setCreating] = useState(false);
  const [renewal,setRenewal] = useState(null);
  const [notice, setNotice] = useState("");
  const counts = requests.data?.counts;

  return (
    <>
      <PageHeading title={expanded ? "Consent requests" : "Institution overview"} description="Request access to specific data fields and track each recipient’s decision." action={expanded ? <button className="primary" onClick={() => { setRenewal(null); setCreating(!creating); }}><Plus fontSize="small" /> New request</button> : <Link className="button primary" to="/institution">Manage requests</Link>} />
      {!expanded && <MetricStrip metrics={[["Awaiting review", counts?.pending], ["Approved", counts?.approved], ["Requests sent", counts?.total]]} />}
      {notice && <p className="notice" role="status">{notice}</p>}
      {creating && <RequestForm key={renewal?.id || "new"} renewal={renewal} onCancel={() => setCreating(false)} onSaved={() => { setCreating(false); requests.refresh(); setNotice("Consent request sent."); }} />}
      <RequestsTable items={requests} onRenew={(request) => { setRenewal(request); setCreating(true); }} />
      {expanded && <AssetCatalog />}
    </>
  );
}

function SystemOverview() {
  const overview = useResource("/admin/overview",20000);
  const data = overview.data;
  const organizations = useResource("/admin/organizations?status=pending&limit=8");
  return (
    <>
      <PageHeading title="System overview" description="Review institution applications, manage data catalogs, and register client applications." action={<Link className="button primary" to="/admin">Open administration</Link>} />
      <FormError message={overview.error} />
      <MetricStrip metrics={[["Applications to review",data?.pending_organizations],["Registered institutions",data?.registered_organizations],["Active API clients",data?.active_clients]]} />
      <MetricStrip metrics={[["Pending consent requests",data?.pending_requests],["Authorization denials · 7 days",data?.recent_denials],["Email failures · 7 days",data?.email_failures]]} />
      <Section title="Pending applications" action={<Link to="/admin">Review applications</Link>}>
        <Feedback {...organizations} value={organizations.data?.items} empty="There are no pending applications.">
          <Table headers={["Institution", "Contact email", "Submitted"]}>{organizations.data?.items?.map((org) => <tr key={org.id}><td>{org.name}</td><td>{org.contact_email}</td><td><DateLabel value={org.created_at} /></td></tr>)}</Table>
        </Feedback>
      </Section>
      <Section title="Recent consent and administration activity" action={<Link to="/audit">Verify audit integrity</Link>}>
        <Feedback {...overview} value={data?.activity} empty="No activity has been recorded.">
          <Table headers={["Event","Institution","Time"]}>{data?.activity.map((event,index) => <tr key={event.created_at+index}>
            <td>{event.decision === "denied" ? "Authorization denied" : readableLabel(event.action)}</td>
            <td>{event.organization || "—"}</td><td><DateTimeLabel value={event.created_at} /></td>
          </tr>)}</Table>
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
