// Run only against a disposable local database and development mail spool.
import assert from "node:assert/strict";
import { readFile, readdir, writeFile } from "node:fs/promises";
import { randomBytes } from "node:crypto";
import { spawn } from "node:child_process";
import { setTimeout as wait } from "node:timers/promises";
import { benchmark } from "./benchmark.mjs";

const api = process.env.DEMO_API_URL || "http://127.0.0.1:18080";
const spool = process.env.DEV_EMAIL_DIR;
const database = process.env.DEMO_DATABASE_URL;
const providerBinary = process.env.DEMO_PROVIDER_BINARY;
const providerURL = "http://127.0.0.1:18081";
const localHosts = new Set(["localhost","127.0.0.1","[::1]"]);
if (!spool || !database || !providerBinary || ![api,database].every((value) => localHosts.has(new URL(value).hostname)) ||
    !/_(test|demo)$/.test(new URL(database).pathname)) {
  throw new Error("Set DEV_EMAIL_DIR, a local DEMO_DATABASE_URL ending in _test or _demo, and DEMO_PROVIDER_BINARY");
}
const runID = randomBytes(5).toString("hex");
const password = randomBytes(18).toString("hex");
const email = (role) => `${role}-${runID}@example.test`;

async function request(path, { body, token, status = 200, base = api } = {}) {
  const response = await fetch(base + path, {
    method: body === undefined ? "GET" : "POST",
    headers: {
      ...(body !== undefined && { "Content-Type": "application/json" }),
      ...(token && { Authorization: `Bearer ${token}` }),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  assert.equal(response.status,status,`${path} returned ${response.status}, expected ${status}`);
  return status === 204 ? undefined : response.json();
}

async function confirm(address) {
  for (let attempt = 0; attempt < 60; attempt++) {
    for (const filename of await readdir(spool)) {
      const mail = await readFile(`${spool}/${filename}`,"utf8");
      if (!mail.startsWith(`To: ${address}\n`)) continue;
      const code = mail.match(/Verification code: (\S+)/)?.[1];
      if (!code) continue;
      await request("/auth/email/verify", { body:{ email:address,password,code }, status:204 });
      return;
    }
    await new Promise((resolve) => setTimeout(resolve, 250));
  }
  throw new Error("Email verification message did not reach the development spool");
}

async function register(role) {
  await request("/users",{body:{email:email(role),password,full_name:`Synthetic ${role}`},status:202});
  await confirm(email(role));
}

async function login(role, status = 200) {
  const response = await request("/auth/login",{body:{email:email(role),password},status});
  return response.data;
}

async function runCommand(binary,args,input) {
  return new Promise((resolve,reject) => {
    const process = spawn(binary,args,{stdio:["pipe","inherit","inherit"]});
    process.on("error",reject);
    process.on("close",code => code === 0 ? resolve() : reject(new Error(`${binary} exited ${code}`)));
    process.stdin.end(input);
  });
}

await register("system");
const promote = `UPDATE users SET user_type = 'system_admin' WHERE email = '${email("system")}';\n`;
const setupDatabase = process.env.DEMO_SETUP_DATABASE_URL || database;
const setupURL = new URL(setupDatabase);
const runtimeURL = new URL(database);
if (setupURL.host !== runtimeURL.host || setupURL.pathname !== runtimeURL.pathname) throw new Error("Demo setup must use the same disposable database");
async function fixtureSQL(statement) {
  if (process.env.DEMO_SQL_RUNNER) await runCommand(process.env.DEMO_SQL_RUNNER,[setupDatabase],statement);
  else await runCommand("psql",[setupDatabase,"-v","ON_ERROR_STOP=1"],statement);
}
await fixtureSQL(promote);
const { token: system } = await login("system");
await register("principal");
await register("other");
const {token: principal,user} = await login("principal");
const {token: other,user:otherUser} = await login("other");
await request("/organizations/signup",{body:{
  organization_name:`Example College ${runID}`,contact_email:email("institution"),
  admin_name:"Synthetic institution",admin_email:email("institution"),password,
},status:202});
await confirm(email("institution"));
await login("institution",401);
const pending = (await request("/admin/organizations?status=pending",{token:system})).data;
const organization = pending.find((value) => value.name === `Example College ${runID}`);
assert.ok(organization);
await request(`/admin/organizations/${organization.id}/approve`,{token:system,body:{}});
const {token: institution} = await login("institution");
for (const field of ["student.programme","student.grade"]) {
  await request("/organization/assets",{token:institution,body:{asset_key:field,description:field,sensitivity_level:2}});
}
await request("/organization/assets",{token:institution,body:{asset_key:"student.name",description:"Student name",sensitivity_level:3}});
const requestBody = {
  recipient_email:email("principal"),asset_keys:["student.programme","student.grade"],
  purposes:["enrolment-verification"],actions:["read"],validity_days:30,
};
const sensitiveRequest = {...requestBody,asset_keys:["student.name"]};
await request("/consent-requests/preview",{token:institution,body:sensitiveRequest,status:400});
await request("/consent-requests",{token:institution,body:{...sensitiveRequest,actions:["write"],request_message:"Enrolment check"},status:400});
const preview = (await request("/consent-requests/preview",{token:institution,
  body:{...sensitiveRequest,request_message:"Enrolment check"}})).data;
assert.equal(preview.request.attributes.field_details["student.name"].sensitive,true);
const consent = (await request("/consent-requests",{token:institution,body:requestBody})).data;
await request("/consent-requests",{token:institution,body:requestBody,status:409});
await request(`/consent-requests/${consent.id}`,{token:other,status:404});
const inbox = (await request("/users/me/notifications",{token:principal})).data;
assert.ok(inbox.unread > 0);
await request(`/users/me/notifications/${inbox.items[0].id}/read`,{token:other,body:{read:true},status:404});
await request(`/users/me/notifications/${inbox.items[0].id}/read`,{token:principal,body:{read:true},status:204});
assert.equal((await request("/users/me/notifications",{token:principal})).data.unread,0);
for (const body of [{}, {approved_fields:null}, {approved_fields:[]}, {approved_fields:["another.field"]}]) {
  await request(`/consent-requests/${consent.id}/approve`,{token:principal,body,status:400});
}
await request(`/consent-requests/user/${user.id}?limit=1`,{token:other,status:403});
const page = (await request(`/consent-requests/user/${user.id}?limit=1`,{token:principal})).data;
assert.equal(page.requests[0].id,consent.id);
const rejected = (await request("/consent-requests",{token:institution,body:{...requestBody,purposes:["rejection-check"]}})).data;
await request(`/consent-requests/${rejected.id}/reject`,{token:principal,body:{}});
await request(`/consent-requests/${rejected.id}/approve`,{token:principal,body:{approved_fields:["student.programme"]},status:409});
await request(`/consent-requests/${rejected.id}/receipt`,{token:principal,status:404});
await request(`/consent-requests/${consent.id}/approve`,{token:principal,body:{approved_fields:["student.programme"]}});
const receipt = (await request(`/consent-requests/${consent.id}/receipt`,{token:principal})).data;
assert.equal(receipt.grants.length,1);
assert.equal(receipt.grants[0].scope,"student.programme");
await request(`/consent-requests/${consent.id}/receipt`,{token:other,status:404});
const grant = receipt.grants[0];
assert.match(consent.id,/^[a-f0-9]{8}(-[a-f0-9]{4}){3}-[a-f0-9]{12}$/i);
await fixtureSQL(`DO $$
BEGIN
  IF (SELECT count(*) FROM consent_artifacts WHERE request_id='${consent.id}') <> 1
     OR NOT EXISTS (SELECT FROM consent_artifacts a JOIN consent_requests r ON r.id=a.request_id
       WHERE r.id='${consent.id}' AND a.user_id=r.user_id AND a.scope='student.programme'
         AND a.valid_to-a.valid_from=interval '30 days' AND a.allowed_actions='{"read":true}'::jsonb) THEN
    RAISE EXCEPTION 'Stored permissions did not match the explicit decision';
  END IF;
END $$;`);
const client = (await request("/clients",{token:system,body:{name:"Synthetic education provider",organization_id:organization.id}})).data;
const providerKey = randomBytes(32).toString("hex");
function startProvider(endpoint,bind) {
  const instance = spawn(providerBinary,[],{stdio:"inherit",env:{...process.env,DEPA_API_URL:endpoint,
    DEMO_BIND:bind,DEMO_CLIENT_ID:client.client.client_id,DEMO_CLIENT_SECRET:client.client_secret,
    DEMO_PROVIDER_KEY:providerKey,DEMO_PRINCIPAL_ID:user.id}});
  instance.once("error",error => console.error("Could not start the provider:",error.message));
  return instance;
}
async function awaitProvider(base) {
  for (let attempt = 0; attempt < 30; attempt++) {
    try { await request("/health",{base}); return; }
    catch (error) { if (attempt === 29) throw error; await wait(200); }
  }
}
const provider = startProvider(api,"127.0.0.1:18081");
async function release(field, purpose, status, grant_id) {
  return request("/records/release",{base:providerURL,token:providerKey,status,body:{user_id:user.id,asset_key:field,purpose,grant_id}});
}
try {
  await awaitProvider(providerURL);
  const allowed = await release("student.programme","enrolment-verification",200,grant.id);
  assert.match(allowed.value,/synthetic/);
  for (const overrides of [{action:"write"},{user_id:otherUser.id},{grant_id:"invalid"}]) {
    const failure = await request("/records/release",{base:providerURL,token:providerKey,status:400,
      body:{user_id:user.id,asset_key:"student.programme",purpose:"enrolment-verification",...overrides}});
    assert.equal(failure.value,undefined);
  }
  const offlineURL = "http://127.0.0.1:18082";
  const offlineProvider = startProvider("http://127.0.0.1:0","127.0.0.1:18082");
  try {
    await awaitProvider(offlineURL);
    const failure = await request("/records/release",{base:offlineURL,token:providerKey,status:503,
      body:{user_id:user.id,asset_key:"student.programme",purpose:"enrolment-verification",grant_id:grant.id}});
    assert.equal(failure.value,undefined);
  } finally {
    offlineProvider.kill();
  }
  await release("student.grade","enrolment-verification",403);
  await release("student.programme","marketing",403);
  await request(`/users/me/grants/${grant.id}/suspend`,{token:principal,body:{}});
  await release("student.programme","enrolment-verification",403);
  await request(`/users/me/grants/${grant.id}/resume`,{token:principal,body:{}});
  await release("student.programme","enrolment-verification",200,grant.id);
  await request(`/consent-requests/${consent.id}/revoke`,{token:principal,body:{}});
  await release("student.programme","enrolment-verification",403);
  await request(`/users/me/grants/${grant.id}/resume`,{token:principal,body:{},status:409});
  const renewal = (await request("/consent-requests",{token:institution,body:{...requestBody,renewal_of:consent.id}})).data;
  assert.equal(renewal.status,"pending");
  await release("student.programme","enrolment-verification",403);
  await request(`/consent-requests/${renewal.id}/approve`,{token:principal,body:{approved_fields:["student.programme"]}});
  await release("student.programme","enrolment-verification",200);
  await release("student.programme","enrolment-verification",403,grant.id);
  await request(`/admin/organizations/${organization.id}/suspend`,{token:system,body:{}});
  await release("student.programme","enrolment-verification",403);
  await request("/users/me",{token:institution,status:401});
  await request(`/admin/organizations/${organization.id}/resume`,{token:system,body:{}});
  await release("student.programme","enrolment-verification",200);
  const shortRequest = (await request("/consent-requests",{token:(await login("institution")).token,
    body:{...requestBody,asset_keys:["student.programme"],purposes:["expiry-check"]}})).data;
  await request(`/consent-requests/${shortRequest.id}/approve`,{token:principal,body:{approved_fields:["student.programme"]}});
  const shortReceipt = (await request(`/consent-requests/${shortRequest.id}/receipt`,{token:principal})).data;
  const expiredID = shortReceipt.grants[0].id;
  assert.match(expiredID,/^[a-f0-9]{8}(-[a-f0-9]{4}){3}-[a-f0-9]{12}$/i);
  await release("student.programme","expiry-check",200,expiredID);
  await fixtureSQL(`UPDATE consent_artifacts SET valid_from=now()-interval '2 days',valid_to=now()-interval '1 day' WHERE id='${expiredID}';\n`);
  await release("student.programme","expiry-check",403,expiredID);
  await request(`/users/me/grants/${expiredID}/revoke`,{token:principal,body:{},status:409});
  const clientCredentials = {client_id:client.client.client_id,client_secret:client.client_secret};
  if (process.env.DEMO_BENCHMARK_OUTPUT) {
    await benchmark({api,file:process.env.DEMO_BENCHMARK_OUTPUT,principal,user,system,requestBody,
      institution:(await login("institution")).token,credentials:clientCredentials,email:email("principal"),password});
  }
  await request(`/clients/${client.client.id}/status`,{token:system,body:{status:"suspended"}});
  await release("student.programme","enrolment-verification",503);
  await request(`/clients/${client.client.id}/status`,{token:system,body:{status:"active"}});
  await release("student.programme","enrolment-verification",200);
  const rotated = (await request(`/clients/${client.client.id}/rotate`,{token:system,body:{}})).data;
  await release("student.programme","enrolment-verification",503);
  await request("/auth/token",{body:clientCredentials,status:401});
  const activeToken = (await request("/auth/token",{body:{client_id:client.client.client_id,client_secret:rotated.client_secret}})).data.access_token;
  const changedOperation = (await request("/verify",{token:activeToken,
    body:{user_id:user.id,asset_key:"student.programme",purpose:"enrolment-verification",action:"write"}})).data;
  assert.equal(changedOperation.allowed,false);
  await request(`/clients/${client.client.id}/status`,{token:system,body:{status:"revoked"}});
  await request("/verify",{token:activeToken,status:401,
    body:{user_id:user.id,asset_key:"student.programme",purpose:"enrolment-verification",action:"read"}});
  const activity = (await request("/activity?action=consent_verified&limit=100",{token:(await login("institution")).token})).data;
  if (!process.env.DEMO_BENCHMARK_OUTPUT) {
    assert.ok(activity.logs.some((row) => row.details.decision === "denied"));
  }
  const integrity = (await request("/admin/audit/verify",{token:system})).data;
  assert.equal(integrity.chain_valid,true);
  assert.ok(integrity.verified_records > 0);
  await request("/auth/logout",{token:principal,body:{},status:204});
  await request("/users/me",{token:principal,status:401});
  if (process.env.E2E_FIXTURE_FILE) {
    await writeFile(process.env.E2E_FIXTURE_FILE,JSON.stringify({
      password,system:email("system"),institution:email("institution"),principal:email("principal"),
    }),{ mode:0o600,flag:"wx" });
  }
  console.log("PASS: separate synthetic provider, granular access, receipts, notification isolation, suspension, revocation, renewal, audit integrity and sign-out");
} finally {
  provider.kill();
}
