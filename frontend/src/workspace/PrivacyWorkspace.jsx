import { useState } from "react";
import { Link } from "react-router-dom";
import { saveDownload } from "./Inbox";
import { fieldLabel, readableLabel } from "./display.mjs";
import { errorMessage, load } from "./session";
import { DateLabel, DateTimeLabel, Feedback, FormError, PageControls, PageHeading, Section, Status, Table, useResource } from "./shared";

export default function PrivacyWorkspace() {
  const [grantsOffset, setGrantsOffset] = useState(0);
  const [historyOffset, setHistoryOffset] = useState(0);
  const [exporting, setExporting] = useState(false);
  const [error, setError] = useState("");
  const data = useResource(`/users/me/privacy?grants_offset=${grantsOffset}&history_offset=${historyOffset}`, 20000);
  const groups = Object.groupBy(data.data?.grants || [], (grant) => grant.organization_id || "historical");
  async function exportData() {
    setExporting(true);
    setError("");
    try {
      const result = await load("/users/me/privacy/export");
      saveDownload("depa-consent-export.json", JSON.stringify(result, null, 2), "application/json");
    } catch (failure) {
      setError(errorMessage(failure));
    } finally {
      setExporting(false);
    }
  }
  return <>
    <PageHeading title="Privacy dashboard" description="See which institutions have your permission and when they last checked it."
      action={<button onClick={exportData} disabled={exporting}>{exporting ? "Exporting…" : "Export my consent data"}</button>} />
    <FormError message={error} />
    <Section title="Who can access my data?">
      <Feedback {...data} value={data.data?.grants} empty="You have no data access grants.">
        {Object.entries(groups).map(([organization, grants]) => <div className="privacy-group" key={organization}>
          <h3>{grants[0].organization || "Legacy permissions"}</h3>
          <Table headers={["Data field","Permission","Status","Expires","Last allowed check","Receipt"]}>
            {grants.map((grant) => <tr key={grant.id}>
              <td><strong>{fieldLabel(grant.field, grant.label)}</strong><small className="mono">{grant.field}</small></td>
              <td>{readableLabel(grant.purpose)}<small>{Object.keys(grant.actions || {}).filter((action) => grant.actions[action]).map(readableLabel).join(", ")}</small></td>
              <td><Status value={grant.status} /></td><td><DateLabel value={grant.valid_to} /></td><td><DateTimeLabel value={grant.last_verified} /></td>
              <td>{grant.request_id ? <Link to={`/receipts/${grant.request_id}`}>View receipt</Link> : "—"}</td>
            </tr>)}
          </Table>
        </div>)}
      </Feedback>
      <PageControls offset={grantsOffset} more={data.data?.more_grants} onChange={setGrantsOffset} />
    </Section>
    <Section title="Authorization history">
      <p className="section-copy">An allowed check records permission at the time of verification. The external provider controls any subsequent data release.</p>
      <Feedback {...data} value={data.data?.history} empty="No authorization checks have been recorded.">
        <Table headers={["Institution","Request","Decision","Time"]}>
          {data.data?.history.map((event, index) => <tr key={event.created_at + index}>
            <td>{event.organization || "Unknown institution"}</td><td>{fieldLabel(event.field)}<small>{readableLabel(event.purpose)} · {readableLabel(event.operation)}</small></td>
            <td><Status value={event.decision === "allowed" ? "allowed" : "denied"} /><small>{readableLabel(event.reason)}</small></td>
            <td><DateTimeLabel value={event.created_at} /></td>
          </tr>)}
        </Table>
      </Feedback>
      <PageControls offset={historyOffset} more={data.data?.more_history} onChange={setHistoryOffset} />
    </Section>
  </>;
}
