import { useState } from "react";
import { errorMessage, load, useSession } from "./session";
import { DateLabel, Feedback, FormError, PageHeading, Section, Table, useResource } from "./shared";

export function ActivityWorkspace() {
  const { user } = useSession();
  const admin = user.user_type === "system_admin";
  const logs = useResource("/activity");
  const [integrity, setIntegrity] = useState(null);
  const [checking, setChecking] = useState(false);
  const [error, setError] = useState("");

  async function verify() {
    setChecking(true);
    setError("");
    try {
      const result = await load("/admin/audit/verify");
      setIntegrity(result.chain_valid);
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setChecking(false);
    }
  }

  return (
    <>
      <PageHeading title={admin ? "System activity" : "Account activity"} description="Review recorded activity from the consent service." action={admin && <button disabled={checking} onClick={verify}>{checking ? "Checking…" : "Verify audit chain"}</button>} />
      <FormError message={error} />
      {integrity !== null && <p className={integrity ? "notice" : "form-error"} role="status">{integrity ? "Audit chain verified." : "The audit chain failed its integrity check."}</p>}
      <Section title="Recent activity" action={<button className="quiet" onClick={logs.refresh}>Refresh</button>}>
        <Feedback {...logs} value={logs.data?.logs} empty="There is no recorded activity yet.">
          <Table headers={["Operation", ...(admin ? ["Actor"] : []), "Result", "Date"]}>
            {logs.data?.logs.map((entry) => <tr key={entry.id}><td className="mono">{entry.action}</td>{admin && <td className="mono">{entry.actor}</td>}<td>{entry.details?.status_code ?? "Recorded"}</td><td><DateLabel value={entry.created_at} /></td></tr>)}
          </Table>
        </Feedback>
      </Section>
    </>
  );
}

export function AnalyticsWorkspace() {
  const { user } = useSession();
  const paths = {
    end_user: `/consent-requests/user/${user.id}`,
    institution_admin: "/consent-requests/requester",
    system_admin: "/admin/consent-requests/pending",
  };
  const requests = useResource(paths[user.user_type]);
  const items = requests.data?.requests;
  const statuses = user.user_type === "system_admin" ? ["pending"] : ["pending", "approved", "rejected", "expired"];

  return (
    <>
      <PageHeading title="Consent analytics" description={user.user_type === "system_admin" ? "Current requests awaiting a recipient decision across the platform." : "Request status totals for your account."} />
      <Section title="Requests by status" action={<button className="quiet" onClick={requests.refresh}>Refresh</button>}>
        <Feedback {...requests} value={items} empty="There are no requests to summarize.">
          <ul className="bars">{statuses.map((status) => {
            const count = items?.filter((item) => item.status === status).length || 0;
            return <li key={status}><span>{status}</span><progress max={items?.length || 1} value={count} aria-label={`${status} requests`} /><strong>{count}</strong></li>;
          })}</ul>
        </Feedback>
      </Section>
    </>
  );
}
