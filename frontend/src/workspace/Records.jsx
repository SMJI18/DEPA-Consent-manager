import api from "../api";
import { saveDownload } from "./Inbox";
import { useState } from "react";
import { errorMessage, load, useSession } from "./session";
import { CopyValue, DateTimeLabel, Feedback, FormError, PageHeading, Section, Table, useResource } from "./shared";
import { readableLabel } from "./display.mjs";

export function ActivityWorkspace() {
  const { user } = useSession();
  const admin = user.user_type === "system_admin";
  const [pages,setPages] = useState([""]);
  const [action,setAction] = useState("");
  const endpoint = `/activity?limit=25&before=${pages.at(-1)}&action=${encodeURIComponent(action)}`;
  const logs = useResource(endpoint);
  const [integrity, setIntegrity] = useState(null);
  const [checking, setChecking] = useState(false);
  const [error, setError] = useState("");

  async function verify() {
    setChecking(true);
    setError("");
    try {
      setIntegrity(await load("/admin/audit/verify"));
    } catch (failure) {
      setIntegrity(null);
      setError(errorMessage(failure));
    } finally {
      setChecking(false);
    }
  }

  async function exportPage() {
    setError("");
    try {
      const { data } = await api.get(endpoint + "&format=csv", { responseType:"text" });
      saveDownload("activity.csv",data,"text/csv");
    } catch (failure) { setError(errorMessage(failure)); }
  }

  return <>
    <PageHeading title={admin ? "System activity" : "Account activity"} description="Review consent decisions and authorization checks." action={admin && <button disabled={checking} onClick={verify}>{checking ? "Checking…" : "Verify audit chain"}</button>} />
    <FormError message={error} />
    {integrity && <section className={integrity.chain_valid ? "notice" : "form-error"} role="status">
      <strong>{integrity.chain_valid ? (integrity.verified_records ? "Audit chain verified" : "Audit log is empty") : "Audit chain failed verification"}</strong>
      <p>{integrity.verified_records} records verified · {new Date(integrity.checked_at).toLocaleString()}</p>
      {integrity.issue && <p>{integrity.issue}{integrity.invalid_record && ` · Record ${integrity.invalid_record}`}</p>}
      {integrity.head_hash && <details><summary>Verified head hash</summary><CopyValue value={integrity.head_hash} label="head hash" /></details>}
    </section>}
    <Section title="Recent activity" action={<div className="actions"><button className="quiet" onClick={logs.refresh}>Refresh</button><button className="quiet" onClick={exportPage} disabled={!logs.data?.logs.length}>Export CSV</button></div>}>
      <div className="table-tools"><label>Event<select value={action} onChange={(event) => { setPages([""]); setAction(event.target.value); }}>
        <option value="">All events</option><option value="consent_verified">Verification</option><option value="consent_request_created">Requests created</option><option value="consent_request_approved">Approvals</option><option value="grant_revoke">Revocations</option>
      </select></label></div>
      <Feedback {...logs} value={logs.data?.logs} empty="There is no recorded activity in this view.">
        <Table headers={["Operation", ...(admin ? ["Actor"] : []), "Decision", "Date"]}>
          {logs.data?.logs.map((entry) => <tr key={entry.id}><td>{readableLabel(entry.action)}
            {admin && <details><summary>Technical details</summary><CopyValue value={entry.id} label="record ID" /><small className="mono">{entry.actor}</small></details>}
          </td>{admin && <td>{entry.actor_name || "Unidentified actor"}</td>}<td>{readableLabel(entry.details?.decision ?? entry.details?.outcome ?? "recorded")}</td><td><DateTimeLabel value={entry.created_at} /></td></tr>)}
        </Table>
      </Feedback>
      {(pages.length > 1 || logs.data?.next_cursor) && <div className="actions pagination">
        <button disabled={pages.length === 1} onClick={() => setPages(pages.slice(0,-1))}>Previous</button>
        <span>Page {pages.length}</span>
        <button disabled={logs.loading || !logs.data?.next_cursor} onClick={() => setPages([...pages,logs.data.next_cursor])}>Next</button>
      </div>}
    </Section>
  </>;
}

export function AnalyticsWorkspace() {
  const { user } = useSession();
  const paths = {
    end_user: `/consent-requests/user/${user.id}?limit=1`,
    institution_admin: "/consent-requests/requester?limit=1",
    system_admin: "/admin/overview",
  };
  const requests = useResource(paths[user.user_type]);
  const counts = requests.data?.counts || { total:requests.data?.pending_requests,pending:requests.data?.pending_requests };
  const statuses = user.user_type === "system_admin" ? ["pending"] : ["pending", "approved", "rejected", "expired"];

  return (
    <>
      <PageHeading title="Consent analytics" description={user.user_type === "system_admin" ? "Current requests awaiting a recipient decision across the platform." : "Request status totals for your account."} />
      <Section title="Requests by status" action={<button className="quiet" onClick={requests.refresh}>Refresh</button>}>
        <Feedback {...requests} value={counts.total ? statuses : []} empty="There are no requests to summarize.">
          <ul className="bars">{statuses.map((status) => {
            const count = counts[status] || 0;
            return <li key={status}><span>{status}</span><progress max={counts.total || 1} value={count} aria-label={`${status} requests`} /><strong>{count}</strong></li>;
          })}</ul>
        </Feedback>
      </Section>
    </>
  );
}
