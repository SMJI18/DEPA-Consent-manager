import { useState } from "react";
import { Feedback, PageHeading, Section, useResource } from "./shared";
import { fieldLabel } from "./display.mjs";

const configuredAPI = import.meta.env.VITE_API_URL || "http://localhost:8080";
const principal = "11111111-1111-4111-8111-111111111111";

function exampleCode(language, url, values) {
  const body = JSON.stringify(values);
  const endpoint = JSON.stringify(url);
  const examples = {
    cURL: [
      `curl --fail-with-body -X POST ${endpoint} -H "Authorization: Bearer $DEPA_ACCESS_TOKEN" -H "Content-Type: application/json" --data-binary @request.json`,
      "", "# Save this payload as request.json", JSON.stringify(values,null,2),
    ],
    JavaScript: [
      `const result = await fetch(${endpoint}, {`,
      '  method: "POST",',
      '  headers: { "Content-Type": "application/json", Authorization: "Bearer " + process.env.DEPA_ACCESS_TOKEN },',
      `  body: JSON.stringify(${body}),`, "});",
      "console.log(result.status, await result.json());",
    ],
    Python: [
      "import json, os, urllib.request, urllib.error", "",
      `request = urllib.request.Request(${endpoint}, method="POST",`,
      `    data=json.dumps(${body}).encode(),`,
      '    headers={"Content-Type": "application/json", "Authorization": "Bearer " + os.environ["DEPA_ACCESS_TOKEN"]})',
      "try:", "    with urllib.request.urlopen(request, timeout=10) as result:", "        print(result.status, json.load(result))",
      "except urllib.error.HTTPError as error:", "    print(error.code, json.load(error))",
    ],
    Go: [
      "package main", "", "import (", '    "bytes"', '    "io"', '    "log"', '    "net/http"', '    "os"', '    "time"', ")", "",
      "func main() {",
      `    request, err := http.NewRequest("POST", ${endpoint}, bytes.NewBufferString(${JSON.stringify(body)}))`,
      "    if err != nil { log.Fatal(err) }",
      '    request.Header.Set("Content-Type", "application/json")',
      '    request.Header.Set("Authorization", "Bearer " + os.Getenv("DEPA_ACCESS_TOKEN"))',
      "    client := http.Client{Timeout: 10*time.Second}", "    result, err := client.Do(request)",
      "    if err != nil { log.Fatal(err) }", "    defer result.Body.Close()", "    log.Print(result.Status)",
      "    _, _ = io.Copy(os.Stdout, result.Body)", "}",
    ],
  };
  return examples[language].join("\n");
}

export default function IntegrationWorkspace() {
  const catalog = useResource("/organization/assets");
  const [field,setField] = useState("");
  const [purpose,setPurpose] = useState("enrolment-verification");
  const [action,setAction] = useState("read");
  const [language,setLanguage] = useState("cURL");
  const [copyStatus,setCopyStatus] = useState("");
  const base = new URL(configuredAPI, window.location.origin).href.replace(/\/$/,"");
  const key = field || catalog.data?.[0]?.asset_key || "";
  const example = key && purpose.trim() ? exampleCode(language,base+"/verify",{user_id:principal,asset_key:key,purpose:purpose.trim(),action}) : "";

  async function copy() {
    try {
      await navigator.clipboard.writeText(example);
      setCopyStatus("Example copied.");
    } catch {
      setCopyStatus("Select and copy the example from the text area.");
    }
  }

  return <>
    <PageHeading title="Developer integration" description="Build a verification request for fields in your institution’s catalog." />
    <Section title="Client authentication">
      <div className="inset">
        <p>Ask a system administrator to register an API client. Exchange its credentials from your provider at <code>POST /auth/token</code>. Set <code>DEPA_ACCESS_TOKEN</code> locally to the short-lived token before running an example.</p>
        <p>Replace the example principal with the ID of an approved synthetic account. The local <code>make smoke</code> workflow runs real verification and provider release checks.</p>
        <div className="actions"><a href={base+"/api/docs/openapi.json"}>OpenAPI specification</a><a href={base+"/api/docs/postman-collection.json"}>Postman collection</a></div>
      </div>
    </Section>
    <Section title="Verification request">
      <Feedback {...catalog} value={catalog.data} empty="Add a field to your institution catalog to build an example.">
        <div className="form inset">
          <div className="form-grid">
            <label>Data field<select value={key} onChange={(event)=>setField(event.target.value)}>{catalog.data?.map((asset)=><option key={asset.id} value={asset.asset_key}>{fieldLabel(asset.asset_key,asset.description)}</option>)}</select></label>
            <label>Purpose<input value={purpose} maxLength={150} onChange={(event)=>setPurpose(event.target.value)} /></label>
            <label>Operation<select value={action} onChange={(event)=>setAction(event.target.value)}><option>read</option><option>write</option><option>share</option></select></label>
            <div><label htmlFor="example-language">Example language</label><select id="example-language" value={language} onChange={(event)=>setLanguage(event.target.value)}>{["cURL","JavaScript","Python","Go"].map((item)=><option key={item}>{item}</option>)}</select></div>
          </div>
          <label>Request example<textarea className="mono" rows="10" readOnly value={example} /></label>
          <div className="actions"><button onClick={copy} disabled={!example}>Copy example</button><span role="status">{copyStatus}</span></div>
        </div>
      </Feedback>
    </Section>
  </>;
}
