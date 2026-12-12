import assert from "node:assert/strict";
import os from "node:os";
import { writeFile } from "node:fs/promises";

// Called only by the local disposable smoke fixture.
export async function benchmark({ api, file, principal, user, institution, system, credentials, requestBody, email, password }) {
  assert.ok(["127.0.0.1", "localhost", "[::1]"].includes(new URL(api).hostname));
  const rows = [];
  async function call(path, token, body) {
    const response = await fetch(api + path, {
      method: body === undefined ? "GET" : "POST",
      headers: { ...(token && {Authorization:`Bearer ${token}`}), ...(body !== undefined && {"Content-Type":"application/json"}) },
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: AbortSignal.timeout(20000),
    });
    const payload = await response.json();
    return { status:response.status, data:payload.data };
  }
  async function measure(operation, concurrency, total, execute) {
    const times = [];
    const failed = {};
    const successes = [];
    let cursor = 0;
    const start = performance.now();
    await Promise.all(Array.from({length:concurrency}, async () => {
      while (cursor < total) {
        const index = cursor++;
        const since = performance.now();
        let result;
        try {
          result = await execute(index);
          if (result.status === 200) successes[index] = result.data;
          else failed[result.status] = (failed[result.status] || 0) + 1;
        } catch {
          failed.transport = (failed.transport || 0) + 1;
        }
        times.push(performance.now() - since);
      }
    }));
    const elapsed = (performance.now()-start)/1000;
    const errors = Object.values(failed).reduce((sum,value)=>sum+value,0);
    times.sort((a,b)=>a-b);
    const percentile = (level) => times[Math.ceil(times.length*level)-1];
    rows.push({operation,concurrency,total,successful:total-errors,failed:errors,failureStatus:failed,
      errorRate:errors/total,throughput:total/elapsed,median:percentile(.5),p95:percentile(.95),p99:percentile(.99),elapsed});
    return successes;
  }
  const tokenResponse = await call("/auth/token",null,credentials);
  assert.equal(tokenResponse.status,200);
  const token = tokenResponse.data.access_token;
  const initialAudit = await call("/admin/audit/verify",system);
  assert.equal(initialAudit.status,200);
  const initialSize = initialAudit.data.verified_records;
  await measure("Password sign-in",1,6,()=>call("/auth/login",null,{email,password}));
  for (const concurrency of [1,10,25,50]) {
    const batch = Math.max(12,concurrency*2);
    await measure("Authenticated request",concurrency,batch,()=>call("/users/me",principal));
    const requests = await measure("Consent request + audit",concurrency,batch,(index)=>call("/consent-requests",institution,{
      ...requestBody, purposes:[`benchmark-${concurrency}-${index}`],asset_keys:["student.programme"],
    }));
    const created = requests.filter(Boolean);
    assert.ok(created.length > 0);
    const approved = await measure("Consent approval + audit",Math.min(concurrency,created.length),created.length,(index)=>
      call(`/consent-requests/${created[index].id}/approve`,principal,{approved_fields:["student.programme"]}));
    const allowed = approved.filter(Boolean);
    assert.ok(allowed.length > 0);
    await measure("Verification + audit",concurrency,batch,async (index)=>{
      const result = await call("/verify",token,{user_id:user.id, asset_key:"student.programme",purpose:allowed[index%allowed.length].purposes[0],action:"read"});
      if (result.status === 200 && !result.data.allowed) return {status:"denied"};
      return result;
    });
    await measure("Paginated requests",concurrency,batch,()=>call(`/consent-requests/user/${user.id}?limit=30&offset=0`,principal));
    await measure("Paginated audit",concurrency,batch,()=>call("/activity?limit=30&offset=0",principal));
    await measure("Verify audit chain",concurrency,batch,async ()=>{
      const result = await call("/admin/audit/verify",system);
      if (result.status === 200 && !result.data.chain_valid) return {status:"invalid_chain"};
      return result;
    });
  }
  const finalAudit = await call("/admin/audit/verify",system);
  assert.equal(finalAudit.data.chain_valid,true);
  await writeFile(file,JSON.stringify({
    platform:`${os.type()} ${os.release()} ${os.arch()}`, cpu:os.cpus()[0].model, cores:os.cpus().length,
    node:process.version,initialSize,finalSize:finalAudit.data.verified_records,rows,
  },null,2)+"\n",{mode:0o600});
}
