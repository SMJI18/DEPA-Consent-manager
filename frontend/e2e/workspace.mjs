import assert from "node:assert/strict";
import { mkdir, readFile, readdir } from "node:fs/promises";
import { randomBytes } from "node:crypto";
import { setTimeout as wait } from "node:timers/promises";
import { chromium } from "playwright-core";

const origin = process.env.E2E_FRONTEND_URL || "http://127.0.0.1:5173";
const fixture = JSON.parse(await readFile(process.env.E2E_FIXTURE_FILE,"utf8"));
const output = process.env.E2E_SCREENSHOTS || "test-results";
const browser = await chromium.launch({ executablePath:process.env.CHROME_BINARY || undefined });
const errors = [];
const networkErrors = [];
const interruptedSessions = new WeakSet();
await mkdir(output,{recursive:true});

async function open(width=1280,height=900) {
  const page = await browser.newPage({ viewport:{width,height}, acceptDownloads:true });
  page.setDefaultTimeout(12000);
  page.on("pageerror",error => errors.push(error.message));
  page.on("console",message => {
    if (message.type() === "error" && !message.text().startsWith("Failed to load resource:")) errors.push(message.text());
  });
  page.on("response",response => {
    if (response.status() >= 500) networkErrors.push(`HTTP ${response.status()} ${new URL(response.url()).pathname}`);
  });
  page.on("requestfailed",request => {
    const reason = request.failure()?.errorText;
    const path = new URL(request.url()).pathname;
    if (reason && reason !== "net::ERR_ABORTED" && !(path === "/users/me" && interruptedSessions.has(page))) networkErrors.push(`${reason} ${path}`);
  });
  return page;
}

async function checkWidth(page) {
  const { width, scrollWidth, elements } = await page.evaluate(() => {
    const width = innerWidth;
    const scrollWidth = document.documentElement.scrollWidth;
    const elements = scrollWidth <= width ? [] : [...document.querySelectorAll("body *")]
      .filter((element) => element.getBoundingClientRect().right > width + 1)
      .slice(0, 8)
      .map((element) => `${element.tagName.toLowerCase()}.${[...element.classList].join(".")}`);
    return { width, scrollWidth, elements };
  });
  assert.ok(scrollWidth <= width, `Horizontal page overflow at ${new URL(page.url()).pathname} (${scrollWidth}px > ${width}px): ${elements.join(", ")}`);
}

async function capture(page, name) {
  await checkWidth(page);
  await page.screenshot({path:`${output}/${name}.png`,animations:"disabled",fullPage:true});
}

async function fill(page,values) {
  for (const [label,value] of Object.entries(values)) await page.getByLabel(label,{exact:true}).fill(value);
}

async function signIn(page,address) {
  await page.goto(origin + "/login");
  await fill(page,{Email:address,Password:fixture.password});
  await page.getByRole("button",{name:"Sign in",exact:true}).click();
  await page.waitForURL("**/dashboard");
}

function apiResponse(page,path,status) {
  return page.waitForResponse((response) => new URL(response.url()).pathname === path && response.status() === status);
}

async function registerInstitution(page, name) {
  await page.goto(origin+"/signup");
  const email = `institution-${randomBytes(8).toString("hex")}@example.test`;
  await fill(page,{"Institution name":name,"Institution email":email,"Administrator name":name,
    "Administrator email":email,Password:fixture.password,"Confirm password":fixture.password});
  await page.getByRole("button",{name:"Submit application"}).click();
  await page.getByRole("heading",{name:"Verify your email"}).waitFor();
  await fill(page,{Password:fixture.password,"Verification code":await readCode(email,"Verification code")});
  await page.getByRole("button",{name:"Verify email"}).click();
  await page.getByRole("heading",{name:"Email verified"}).waitFor();
  return email;
}

async function downloadContents(page, button, suffix) {
  const downloaded = page.waitForEvent("download");
  await page.getByRole("button",{name:button}).click();
  const download = await downloaded;
  assert.ok(download.suggestedFilename().endsWith(suffix));
  return readFile(await download.path(),"utf8");
}

async function readCode(email,label) {
  const spool = process.env.DEV_EMAIL_DIR;
  for (let attempt=0;attempt<60;attempt++) {
    const messages = await Promise.all((await readdir(spool)).map((file) => readFile(`${spool}/${file}`,"utf8")));
    const code = messages.find((item) => item.startsWith(`To: ${email}\n${label}: `))?.split("\n")[1].split(": ")[1];
    if (code) return code;
    await wait(250);
  }
  throw new Error("Account email did not arrive in the private development spool");
}

try {
  const guest = await open();
  await guest.goto(origin + "/administration-does-not-exist");
  await guest.getByRole("heading",{name:"Page not found"}).waitFor();
  await guest.getByRole("link",{name:"Return to DEPA"}).click();
  await guest.waitForURL("**/login");
  await guest.goto(origin + "/admin");
  await guest.waitForURL("**/login");
  await guest.goto(origin + "/login");
  await capture(guest,"login");
  await guest.getByRole("link",{name:"Create a personal account"}).click();
  const email = `browser-${randomBytes(8).toString("hex")}@example.test`;
  await fill(guest,{"Full name":"Browser fixture",Email:email,Password:fixture.password});
  await guest.getByRole("button",{name:"Create account"}).click();
  await guest.getByRole("heading",{name:"Verify your email"}).waitFor();
  await fill(guest,{Password:fixture.password,"Verification code":"A".repeat(43)});
  await guest.getByRole("button",{name:"Verify email"}).click();
  await guest.getByText("The code is invalid or expired",{exact:true}).waitFor();
  await fill(guest,{Password:fixture.password,"Verification code":await readCode(email,"Verification code")});
  await guest.getByRole("button",{name:"Verify email"}).click();
  await guest.getByRole("heading",{name:"Email verified"}).waitFor();
  await signIn(guest,email.toUpperCase());
  const storedSession = await guest.evaluate(() => sessionStorage.getItem("depa.session"));
  assert.ok(storedSession,"successful login should persist the session");
  interruptedSessions.add(guest);
  await guest.route("**/users/me",(route) => route.abort("connectionfailed"));
  await guest.reload();
  await guest.getByText("The workspace could not verify your session. Try again.",{exact:true}).waitFor();
  assert.ok(await guest.evaluate((token) => sessionStorage.getItem("depa.session") === token,storedSession),
    "a temporary network failure should preserve the session");
  await guest.unroute("**/users/me");
  interruptedSessions.delete(guest);
  await guest.getByRole("button",{name:"Retry session check"}).click();
  await guest.getByRole("heading",{name:"Consent overview"}).waitFor();
  const second = await open(360,760);
  await signIn(second,email);
  await guest.goto(origin+"/account");
  await guest.getByText("Current session",{exact:true}).waitFor();
  await capture(guest,"account-security");
  await guest.getByLabel("Theme",{exact:true}).selectOption("dark");
  await guest.waitForFunction(() => document.documentElement.dataset.theme === "dark");
  await guest.reload();
  await guest.getByLabel("Theme",{exact:true}).waitFor();
  assert.equal(await guest.locator("html").getAttribute("data-theme"),"dark");
  await capture(guest,"account-security-dark");
  await guest.getByLabel("Theme",{exact:true}).selectOption("system");
  await guest.getByRole("button",{name:"Revoke session"}).click();
  await guest.getByRole("button",{name:"Revoke session"}).waitFor({state:"hidden"});
  await second.reload();
  await second.waitForURL("**/login");
  await second.getByRole("link",{name:"Forgot your password?"}).click();
  await second.getByRole("heading",{name:"Reset your password"}).waitFor();
  await fill(second,{Email:email});
  await second.getByLabel("Email",{exact:true}).press("Enter");
  await second.getByLabel("Reset code",{exact:true}).waitFor();
  const newPassword = randomBytes(18).toString("hex");
  await fill(second,{"Reset code":await readCode(email,"Password reset code"),"New password":newPassword});
  await second.getByRole("button",{name:"Update password"}).click();
  await second.getByText("Your password was updated.",{exact:false}).waitFor();
  await guest.reload();
  await guest.waitForURL("**/login");
  await fill(guest,{Email:email,Password:newPassword});
  await guest.getByRole("button",{name:"Sign in",exact:true}).click();
  await guest.waitForURL("**/dashboard");
  await guest.goto(origin+"/account");
  await fill(guest,{"Current password":newPassword,"New password":fixture.password});
  await guest.getByRole("button",{name:"Change password",exact:true}).click();
  await guest.waitForURL("**/login");

  const admin = await open();
  await signIn(admin,fixture.system);
  await capture(admin,"system-overview");
  await admin.getByRole("link",{name:"Activity",exact:true}).click();
  await admin.getByRole("button",{name:"Verify audit chain"}).click();
  await admin.getByText("Audit chain verified",{exact:true}).waitFor();
  await capture(admin,"audit");
  await admin.getByRole("button",{name:"Next",exact:true}).click();
  await admin.getByText("Page 2",{exact:true}).waitFor();
  await admin.getByRole("button",{name:"Previous",exact:true}).click();
  await admin.getByText("Page 2",{exact:true}).waitFor({state:"hidden"});
  await admin.getByLabel("Event").selectOption("consent_verified");
  await admin.getByRole("cell",{name:/Consent verified/}).first().waitFor();
  assert.match(await downloadContents(admin,"Export CSV","activity.csv"), /ID,Actor,Action,Decision,Date\r?\n/);
  await admin.getByRole("link",{name:"Analytics",exact:true}).click();
  await admin.getByRole("heading",{name:"Consent analytics"}).waitFor();

  const secondInstitution = await open(1280,850);
  const rejectedApplication = await open(390,844);
  const run = randomBytes(5).toString("hex");
  const secondaryName = `Browser Institution B ${run}`;
  const rejectedName = `Browser Rejected ${run}`;
  const secondaryEmail = await registerInstitution(secondInstitution,secondaryName);
  await registerInstitution(rejectedApplication,rejectedName);
  await admin.getByRole("link",{name:"Administration",exact:true}).click();
  const application = (name) => admin.getByRole("row").filter({hasText:name});
  await application(secondaryName).getByRole("button",{name:"Review"}).click();
  await admin.getByRole("button",{name:"Approve institution"}).click();
  await admin.getByText("Institution approved.",{exact:true}).waitFor();
  await application(rejectedName).getByRole("button",{name:"Review"}).click();
  await admin.getByRole("button",{name:"Reject application"}).click();
  await admin.getByText("Application rejected.",{exact:true}).waitFor();
  await admin.getByLabel("Application status").selectOption("rejected");
  await application(rejectedName).waitFor();
  await admin.getByLabel("Application status").selectOption("approved");
  await application(secondaryName).getByRole("button",{name:"Manage"}).click();
  await admin.getByRole("button",{name:"Suspend institution"}).click();
  await admin.getByText("Institution suspended.",{exact:true}).waitFor();
  await admin.getByLabel("Application status").selectOption("suspended");
  await application(secondaryName).getByRole("button",{name:"Manage"}).click();
  await admin.getByRole("button",{name:"Resume institution"}).click();
  await admin.getByText("Institution resumed.",{exact:true}).waitFor();

  await admin.getByRole("button",{name:"API clients",exact:true}).click();
  await admin.getByRole("button",{name:"Register client"}).click();
  const clientName = `Browser client ${run}`;
  await fill(admin,{"Client name":clientName});
  await admin.getByLabel("Organization",{exact:true}).selectOption({label:secondaryName});
  await admin.getByRole("button",{name:"Create client"}).click();
  await admin.getByText("Client credentials",{exact:true}).waitFor();
  const previousClientSecret = await admin.getByLabel("Client secret").inputValue();
  assert.ok(previousClientSecret);
  await admin.getByRole("button",{name:"Dismiss"}).click();
  const clientRow = admin.getByRole("row").filter({hasText:clientName});
  await clientRow.getByRole("button",{name:"Rotate secret",exact:true}).click();
  await admin.getByRole("button",{name:"Confirm secret rotation",exact:true}).click();
  await admin.getByText("Client credentials",{exact:true}).waitFor();
  assert.ok(await admin.getByLabel("Client secret").inputValue() !== previousClientSecret,"rotation should generate a different secret");
  await admin.getByRole("button",{name:"Dismiss"}).click();
  for (const [action,state] of [["Suspend","suspended"],["Resume","active"],["Revoke client","revoked"]]) {
    await clientRow.getByRole("button",{name:action,exact:true}).click();
    await admin.getByRole("button",{name:"Confirm status change"}).click();
    await clientRow.getByText(state,{exact:true}).waitFor();
  }
  await capture(admin,"admin-clients");

  await signIn(secondInstitution,secondaryEmail);
  await secondInstitution.getByRole("link",{name:"Requests",exact:true}).click();
  await secondInstitution.getByRole("button",{name:"Add data field"}).click();
  await fill(secondInstitution,{"Field key":"browser.second-field",Description:"Second institution browser fixture"});
  await secondInstitution.getByRole("button",{name:"Save data field"}).click();
  await secondInstitution.getByText("browser.second-field",{exact:true}).waitFor();
  await secondInstitution.getByRole("button",{name:"New request"}).click();
  await fill(secondInstitution,{"Recipient email":fixture.principal,Purpose:"Browser independent institution"});
  await secondInstitution.getByRole("checkbox",{name:/browser.second-field/}).check();
  assert.equal(await secondInstitution.getByRole("checkbox",{name:/student.programme/}).count(),0);
  await secondInstitution.getByRole("button",{name:"Preview request"}).click();
  await secondInstitution.getByRole("heading",{name:"Recipient preview"}).waitFor();
  const independentCreate = apiResponse(secondInstitution,"/consent-requests",200);
  await secondInstitution.getByRole("button",{name:"Send request"}).click();
  const independentID = (await (await independentCreate).json()).data.id;
  await secondInstitution.getByText("Consent request sent.",{exact:true}).waitFor();
  await secondInstitution.getByLabel("Search requests").fill("no browser request matches");
  await secondInstitution.getByText("No requests match this view.").waitFor();
  await secondInstitution.getByLabel("Search requests").fill("independent institution");
  await secondInstitution.getByRole("row").filter({hasText:"Browser independent institution"}).waitFor();
  await secondInstitution.goto(origin+"/admin");
  await secondInstitution.getByRole("heading",{name:"Access unavailable"}).waitFor();

  const institution = await open(1024,820);
  await signIn(institution,fixture.institution);
  await capture(institution,"institution-overview");
  await institution.goto(origin+`/requests/${independentID}`);
  await institution.getByText("Request not found",{exact:true}).waitFor();
  await institution.getByRole("link",{name:"Integration",exact:true}).click();
  await institution.getByRole("heading",{name:"Developer integration"}).waitFor();
  await institution.getByLabel("Example language").selectOption("Go");
  assert.match(await institution.getByLabel("Request example").inputValue(),/DEPA_ACCESS_TOKEN/);
  await capture(institution,"developer-integration");
  await institution.getByRole("link",{name:"Requests",exact:true}).click();
  await institution.getByRole("button",{name:"New request"}).click();
  await fill(institution,{"Recipient email":fixture.principal,Purpose:"Browser review"});
  await institution.getByRole("checkbox",{name:/student.programme/}).check();
  await institution.getByRole("checkbox",{name:/student.grade/}).check();
  await capture(institution,"request-form-tablet");
  let finishPreview;
  let markPreviewReady;
  const previewBlocked = new Promise((resolve) => { finishPreview = resolve; });
  const previewReady = new Promise((resolve) => { markPreviewReady = resolve; });
  await institution.route("**/consent-requests/preview",async (route) => {
    const response = await route.fetch();
    markPreviewReady();
    await previewBlocked;
    await route.fulfill({response});
  },{times:1});
  await institution.getByRole("button",{name:"Preview request",exact:true}).click();
  await previewReady;
  await institution.getByLabel("Purpose",{exact:true}).fill("Browser revised review");
  finishPreview();
  await institution.getByRole("button",{name:"Preview request",exact:true}).waitFor();
  assert.equal(await institution.getByRole("heading",{name:"Recipient preview"}).count(),0);
  await institution.getByLabel("Purpose",{exact:true}).fill("Browser review");
  const previewRequest = institution.waitForRequest((request) => new URL(request.url()).pathname === "/consent-requests/preview" && request.method() === "POST");
  await institution.getByRole("button",{name:"Preview request",exact:true}).click();
  await institution.getByRole("heading",{name:"Recipient preview"}).waitFor();
  const createRequest = institution.waitForRequest((request) => new URL(request.url()).pathname === "/consent-requests" && request.method() === "POST");
  await institution.getByRole("button",{name:"Send request",exact:true}).click();
  await institution.getByText("Consent request sent.",{exact:true}).waitFor();
  assert.deepEqual((await createRequest).postDataJSON(),(await previewRequest).postDataJSON());

  const recipient = await open(390,844);
  await signIn(recipient,fixture.principal);
  await recipient.goto(origin+`/requests/${independentID}`);
  await recipient.getByRole("button",{name:"Reject request",exact:true}).click();
  await recipient.getByText("Request rejected",{exact:true}).waitFor();
  assert.equal(await recipient.getByRole("link",{name:"View consent receipt"}).count(),0);
  await recipient.goto(origin+"/admin");
  await recipient.getByRole("heading",{name:"Access unavailable"}).waitFor();
  await recipient.getByRole("link",{name:/Notifications/}).click();
  await recipient.getByRole("heading",{name:"Notifications"}).waitFor();
  const notification = recipient.getByRole("link",{name:"New consent request",exact:true}).first();
  await notification.waitFor();
  await capture(recipient,"notifications-mobile");
  await recipient.getByRole("button",{name:"Mark all as read"}).click();
  await recipient.waitForFunction(() => Array.from(document.querySelectorAll("button")).some(
    (button) => button.textContent === "Mark all as read" && button.disabled
  ));
  await notification.click();
  await recipient.getByRole("heading",{name:"Browser review",exact:true}).waitFor();
  await capture(recipient,"request-review-mobile");
  assert.equal(await recipient.getByRole("checkbox",{name:/student.grade/}).isChecked(),false);
  await recipient.getByRole("checkbox",{name:/student.programme/}).check();
  await recipient.getByRole("button",{name:"Approve selected fields"}).click();
  await recipient.getByRole("link",{name:"View consent receipt"}).click();
  await recipient.getByRole("heading",{name:"Consent receipt"}).waitFor();
  const receipt = JSON.parse(await downloadContents(recipient,"Download JSON",".json"));
  assert.deepEqual(receipt.grants.map((grant) => grant.scope),["student.programme"]);
  await capture(recipient,"receipt-mobile");
  await recipient.getByRole("heading",{name:"Consent timeline"}).waitFor();
  await recipient.getByText("Selected grants approved",{exact:true}).waitFor();
  await recipient.getByRole("link",{name:"Privacy",exact:true}).click();
  await recipient.getByRole("heading",{name:"Privacy dashboard"}).waitFor();
  await recipient.getByText("Enrolled programme",{exact:true}).first().waitFor();
  const personalExport = JSON.parse(await downloadContents(recipient,"Export my consent data","depa-consent-export.json"));
  assert.ok(personalExport.requests.some((request) => request.id === independentID && request.status === "rejected"));
  assert.ok(personalExport.requests.every((request) => request.user_id === receipt.principal_id));
  assert.ok(personalExport.receipts.every((item) => item.principal_id === receipt.principal_id));
  assert.doesNotMatch(JSON.stringify(personalExport), /"(password_hash|token_hash|client_secret|session_token)":/);
  await capture(recipient,"privacy-mobile");
  await recipient.getByRole("link",{name:"Overview",exact:true}).click();
  await recipient.getByRole("heading",{name:"Consent overview"}).waitFor();
  await capture(recipient,"recipient-overview-mobile");
  const grantRow = recipient.getByRole("table",{name:"Organization table"}).getByRole("row").filter({hasText:"Browser review"}).filter({hasText:"Enrolled programme"}).last();
  await grantRow.getByRole("button",{name:"Suspend",exact:true}).click();
  await recipient.getByText("Access suspended.",{exact:true}).waitFor();
  await grantRow.getByRole("button",{name:"Resume",exact:true}).click();
  await recipient.getByText("Access resumed.",{exact:true}).waitFor();
  await grantRow.getByRole("button",{name:"Revoke",exact:true}).click();
  await grantRow.getByRole("button",{name:"Confirm revoke",exact:true}).click();
  await recipient.getByText("Access revoked.",{exact:true}).waitFor();
  for (const width of [1920,1440,1280,1024,768,390,360]) {
    for (const page of [admin,institution,secondInstitution,recipient]) {
      await page.setViewportSize({width,height:900});
      await checkWidth(page);
    }
  }
  await recipient.getByRole("button",{name:"Sign out"}).click();
  await recipient.waitForURL("**/login");
  await recipient.reload();
  await recipient.getByRole("heading",{name:"Sign in"}).waitFor();
  for (const width of [1920,1440,1280,1024,768,390,360]) {
    await recipient.setViewportSize({width,height:820});
    await checkWidth(recipient);
  }
  assert.deepEqual(errors,[]);
  assert.deepEqual(networkErrors,[]);
  console.log("PASS: browser registration, verification, recovery, session revocation, themes, independent institution registration and isolation, administration, client lifecycle, audit navigation/export, request preview and decisions, timeline, receipts, privacy export, responsive widths, and sign-out");
} finally {
  await browser.close();
}
