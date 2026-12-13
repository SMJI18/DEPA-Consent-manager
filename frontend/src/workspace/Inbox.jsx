import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { errorMessage, submit, useSession } from "./session";
import { CopyValue, DateLabel, DateTimeLabel, Feedback, FormError, PageControls, PageHeading, Section, Status, Table, useResource } from "./shared";
import { Decision } from "./ConsentWorkspace";
import { fieldLabel, readableLabel } from "./display.mjs";

export function saveDownload(filename, contents, type) {
  const url = URL.createObjectURL(new Blob([contents], { type }));
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  link.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function notificationTarget(item) {
  if (item.kind === "request") return `/requests/${item.target_id}`;
  if (item.kind === "receipt") return `/receipts/${item.target_id}`;
  if (item.kind === "grant") return `/dashboard#grant-${item.target_id}`;
  if (item.kind === "institution") return "/institution";
  if (item.kind === "account") return "/account";
  return null;
}

export function InboxWorkspace() {
  const [offset,setOffset] = useState(0);
  const [filter,setFilter] = useState("");
  const [error,setError] = useState("");
  const [changing,setChanging] = useState("");
  const inbox = useResource(`/users/me/notifications?offset=${offset}&filter=${filter}`,20000);

  async function update(item) {
    setChanging(item?.id || "all");
    setError("");
    try {
      if (item) await submit(`/users/me/notifications/${item.id}/read`,{ read: !item.read_at });
      else await submit("/users/me/notifications/read-all");
      inbox.refresh();
      window.dispatchEvent(new Event("depa:inbox"));
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setChanging("");
    }
  }

  return <>
    <PageHeading title="Notifications" description="Consent decisions and account updates." />
    <FormError message={error} />
    <Section title="Inbox" action={<button className="quiet" onClick={() => update()} disabled={Boolean(changing) || !inbox.data?.unread}>Mark all as read</button>}>
      <div className="table-tools"><label>Show<select value={filter} onChange={(event) => {setFilter(event.target.value);setOffset(0);}}>
        <option value="">All notifications</option><option value="unread">Unread</option><option value="read">Read</option>
      </select></label></div>
      <Feedback {...inbox} value={inbox.data?.items} empty="There are no notifications on this page.">
        <ul className="inbox-list">{inbox.data?.items.map((item) => {
          const target = notificationTarget(item);
          return <li key={item.id}>
            <div>{target ? <Link to={target}><strong>{item.title}</strong></Link> : <strong>{item.title}</strong>}
              {!item.read_at && <span className="unread-dot" aria-label="Unread" role="img" />}
              <p>{item.message}</p><small>{{action:"Action required",security:"Security",information:"Information"}[item.category]} · <DateTimeLabel value={item.created_at} /></small>
            </div>
            <button className="quiet" disabled={changing === item.id} onClick={() => update(item)}>{item.read_at ? "Mark unread" : "Mark read"}</button>
          </li>;
        })}</ul>
      </Feedback>
      <PageControls offset={offset} more={inbox.data?.items.length === 30} onChange={setOffset} />
    </Section>
  </>;
}

const timelineLabels = {
  consent_request_created:"Request created",consent_renewal_requested:"Renewal requested",
  consent_request_approved:"Selected grants approved",consent_request_rejected:"Request rejected",
  grant_suspend:"Grant suspended",grant_resume:"Grant resumed",grant_revoke:"Grant revoked",
  recipient_notified:"Recipient notified in their inbox",consent_request_expired:"Request deadline passed",grant_expired:"Grant expired",
};

function ConsentTimeline({ id }) {
  const timeline = useResource(`/consent-requests/${id}/timeline`);
  return <Section title="Consent timeline">
    <Feedback {...timeline} value={timeline.data} empty="No recorded lifecycle events.">
      <ol className="timeline">{timeline.data?.map((event,index) => <li key={event.created_at + index}>
        <strong>{timelineLabels[event.action]}</strong><DateTimeLabel value={event.created_at} />
      </li>)}</ol>
    </Feedback>
  </Section>;
}

export function RequestWorkspace() {
  const { id } = useParams();
  const { user } = useSession();
  const item = useResource(`/consent-requests/${id}`);
  const request = item.data;
  if (item.error || item.loading || !request) return <p className="state" role={item.error ? "alert" : "status"}>{item.error || "Loading request…"}</p>;

  return <>
    <PageHeading title="Consent request" description={request.requester_name || "Review the requested access and its decision."} />
    {request.status === "pending" && request.user_id === user.id && user.user_type === "end_user" ?
      <Decision key={request.id} request={request} onSaved={item.refresh} /> :
      <Section title={request.requester_name || "Request details"}>
        <div className="form inset">
          <Status value={request.status} />
          <p>{request.request_message || "No message was provided."}</p>
          <p><strong>Purpose</strong> {request.purposes.map(readableLabel).join(", ")}</p>
          <p><strong>Requested fields</strong> {request.asset_keys.map((field) => fieldLabel(field, request.attributes?.field_details?.[field]?.label)).join(", ")}</p>
          <p><strong>Operations</strong> {request.actions.join(", ")}</p>
          <p><strong>Review deadline</strong> <DateLabel value={request.expires_at} /></p>
          {request.status === "approved" && <Link to={`/receipts/${id}`}>View consent receipt</Link>}
        </div>
      </Section>}
    <ConsentTimeline key={`${id}:${request.status}`} id={id} />
  </>;
}

export function ReceiptWorkspace() {
  const { id } = useParams();
  const { user } = useSession();
  const result = useResource(`/consent-requests/${id}/receipt`);
  const [confirm,setConfirm] = useState(false);
  const [error,setError] = useState("");
  const [working,setWorking] = useState(false);
  const receipt = result.data;
  const canRevoke = user.user_type === "end_user" && receipt?.grants.some((grant) => ["active","suspended"].includes(grant.lifecycle_status || grant.status));

  async function revoke() {
    setWorking(true);
    setError("");
    try {
      await submit(`/consent-requests/${id}/revoke`);
      setConfirm(false);
      result.refresh();
    } catch (failure) {
      setError(errorMessage(failure));
    } finally { setWorking(false); }
  }

  return <>
    <PageHeading title="Consent receipt" description={receipt?.organization || "Approved fields and their current authorization status."}
      action={receipt && <button onClick={() => saveDownload(`consent-${id}.json`,JSON.stringify(receipt,null,2),"application/json")}>Download JSON</button>} />
    {receipt && <>
      <dl className="receipt-meta"><div><dt>Approved</dt><dd><DateTimeLabel value={receipt.approved_at} /></dd></div></dl>
      <details className="technical"><summary>Technical identifiers</summary>
        <dl className="receipt-meta"><div><dt>Request ID</dt><dd><CopyValue value={id} label="request ID" /></dd></div>
          <div><dt>Principal ID</dt><dd><CopyValue value={receipt.principal_id} label="principal ID" /></dd></div></dl>
      </details>
    </>}
    <Section title="Authorized fields">
      <Feedback {...result} value={receipt?.grants} empty="This receipt contains no fields.">
        <Table headers={["Field","Purpose","Operations","Status","Valid from","Valid until"]}>
          {receipt?.grants.map((grant) => <tr key={grant.id}><td>{fieldLabel(grant.scope,receipt.field_details?.[grant.scope]?.label)}<small className="mono">{grant.scope}</small></td><td>{readableLabel(grant.purpose)}</td><td>{Object.keys(grant.allowed_actions).map(readableLabel).join(", ")}</td><td><Status value={grant.status} /></td><td><DateLabel value={grant.valid_from} /></td><td><DateLabel value={grant.valid_to} /></td></tr>)}
        </Table>
      </Feedback>
    </Section>
    <FormError message={error} />
    {canRevoke && <div className="actions">
      {confirm ? <><button className="danger" disabled={working} onClick={revoke}>Confirm revocation of all fields</button><button className="quiet" disabled={working} onClick={() => setConfirm(false)}>Cancel</button></> : <button className="danger" onClick={() => setConfirm(true)}>Revoke all fields</button>}
    </div>}
    <ConsentTimeline key={`${id}:${receipt?.grants.map((grant) => grant.lifecycle_status || grant.status).join(",")}`} id={id} />
  </>;
}
