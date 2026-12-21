import assert from "node:assert/strict";
import { chromium } from "playwright-core";

const origin = process.env.E2E_FRONTEND_URL || "http://localhost:5173";
const browser = await chromium.launch({ executablePath: process.env.CHROME_BINARY || undefined,
  args: ["--enable-unsafe-swiftshader"] });
const errors = [];

async function open(reducedMotion, webgl = true) {
  const page = await browser.newPage({ reducedMotion, viewport: {width:1120,height:760} });
  page.setDefaultTimeout(7500);
  page.on("pageerror", error => errors.push(error.message));
  await page.addInitScript(enabled => {
    if (!enabled) {
      const original = HTMLCanvasElement.prototype.getContext;
      HTMLCanvasElement.prototype.getContext = function(type, ...rest) {
        return type.includes("webgl") ? null : original.call(this,type,...rest);
      };
      return;
    }
    window.draws = 0;
    const original = WebGLRenderingContext.prototype.drawArrays;
    WebGLRenderingContext.prototype.drawArrays = function(...args) {
      window.draws++;
      window.grains = args[2];
      return original.apply(this,args);
    };
  },webgl);
  await page.goto(origin);
  await page.waitForURL("**/login");
  await page.getByRole("heading",{name:"Sign in",exact:true}).waitFor();
  assert.equal(await page.title(),"DEPA Consent Manager");
  await page.getByRole("button",{name:"Sign in",exact:true}).waitFor();
  assert.equal(await page.locator("canvas").getAttribute("aria-hidden"),"true");
  if (webgl) await page.waitForFunction(()=>window.draws>0);
  return page;
}

async function still(page) {
  const before = await page.evaluate(()=>window.draws);
  await page.waitForTimeout(250);
  assert.equal(await page.evaluate(()=>window.draws),before);
}

async function counts(page,expected) {
  await page.waitForFunction(values => {
    const numbers = [...document.querySelectorAll("[data-channel] strong")];
    return numbers.length === 4 && numbers.every((n,i)=>Number(n.textContent)===values[i]);
  },expected);
}

try {
  const page = await open("no-preference");
  await page.waitForFunction(()=>window.draws>2 && window.grains===26000);
  const posted = [];
  page.on("request", req => { if (req.method() === "POST") posted.push(req.url()); });
  await counts(page,[120,72,30,18]);
  assert.equal(await page.getByRole("slider").count(),0);
  assert.ok(await page.locator(".eyebrow").evaluateAll(labels => labels.every(el =>
    getComputedStyle(el,"::before").content === "none")));
  assert.equal(await page.locator(".flow-context strong").textContent(),"Qualification check");
  await page.getByRole("checkbox",{name:"Include pending"}).uncheck();
  await counts(page,[90,72,0,18]);
  await page.getByRole("button",{name:"Next example"}).click();
  await counts(page,[160,144,0,16]);
  assert.equal(await page.locator(".flow-context strong").textContent(),"Patient registration");
  const receipt = page.getByRole("button",{name:"Flip sample consent receipt"});
  await page.getByRole("link",{name:"Consent receipt",exact:true}).click();
  assert.deepEqual(await page.locator("#receipt li b").allTextContents(),["144","0","16"]);
  assert.equal(await receipt.locator("strong").textContent(),"Willow Clinic");
  await receipt.press("Space");
  assert.equal(await receipt.getAttribute("aria-pressed"),"true");
  assert.match(await receipt.locator("#sample-back").textContent(),/Patient registration/);
  await receipt.press("Enter");
  assert.equal(await receipt.getAttribute("aria-pressed"),"false");
  await page.getByRole("link",{name:"Activity",exact:true}).click();
  await page.getByRole("combobox",{name:"Month"}).selectOption({label:"June"});
  assert.match(await page.locator("#activity [role=status]").textContent(),/Approved 20/);
  await page.locator(".column").first().hover();
  assert.match(await page.locator("#activity [role=status]").textContent(),/Approved 18/);
  assert.deepEqual(posted,[]);
  await page.locator(".access-close a").first().click();
  await page.waitForURL("**/login#start");
  await page.getByRole("button",{name:"Show password"}).click();
  assert.equal(await page.getByLabel("Password",{exact:true}).getAttribute("type"),"text");
  await page.getByRole("button",{name:"Hide password"}).click();

  for (const [width,height] of [[1440,900],[1024,768],[820,768],[768,1024],[430,932],[390,844],[360,740],[320,568],[568,320],[852,393]]) {
    await page.setViewportSize({width,height});
    assert.ok(await page.evaluate(()=>document.body.scrollWidth<=innerWidth),"Overflow at "+width+"x"+height);
    assert.deepEqual(await page.evaluate(()=>[...document.querySelectorAll(".access a,.access button,.access h1,.access input,[data-channel]")]
      .filter(el=>el.getBoundingClientRect().right>innerWidth+1 || el.getBoundingClientRect().left < -1)
      .map(el=>el.textContent)),[],"Off screen at "+width+"x"+height);
    if (width === 390) {
      await page.locator("canvas").scrollIntoViewIfNeeded();
      await page.waitForFunction(()=>window.grains===9000);
      const menu = page.getByRole("button",{name:"About DEPA"});
      await menu.click();
      await page.getByRole("link",{name:"How it works"}).waitFor();
      await page.keyboard.press("Escape");
      assert.equal(await menu.getAttribute("aria-expanded"),"false");
      await menu.click();
      await page.getByRole("link",{name:"How it works"}).click();
      await page.waitForURL("**/login#how");
      assert.equal(await menu.getAttribute("aria-expanded"),"false");
    }
  }
  await page.setViewportSize({width:1120,height:760});
  for (const [name,href] of [["Register an institution","/signup"],["Forgot your password?","/recover"],
    ["Create a personal account","/register"],["Verify your email","/verify-email"]]) {
    const link = page.getByRole("link",{name,exact:true});
    assert.equal(await link.getAttribute("href"),href);
    await link.click();
    await page.waitForURL("**"+href);
    await page.getByRole("link",{name:"Back to sign in"}).waitFor();
    await still(page);
    await page.getByRole("link",{name:"Back to sign in"}).click();
    await page.waitForURL("**/login");
    await page.getByRole("heading",{name:"Sign in",exact:true}).waitFor();
  }
  await page.close();
  console.log("PASS consent flow, sample controls, responsive layout, account links and cleanup");

  const slow = await open("reduce");
  await slow.waitForTimeout(250);
  await still(slow);
  const before = await slow.evaluate(()=>window.draws);
  const next = slow.getByRole("button",{name:"Next example"});
  await next.press("Enter");
  await counts(slow,[200,144,40,16]);
  assert.ok(await slow.evaluate(()=>window.draws)>before);
  for (const expected of [[80,36,32,12],[160,96,32,32],[120,72,30,18]]) {
    await next.press("Space");
    await counts(slow,expected);
  }
  await still(slow);
  await slow.close();

  const fallback = await open("reduce",false);
  await fallback.waitForFunction(()=>document.querySelectorAll(".stream-fallback path[d]").length===3);
  await fallback.getByRole("checkbox").uncheck();
  await counts(fallback,[90,72,0,18]);
  assert.equal(await fallback.locator(".stream-fallback .pending").getAttribute("stroke-width"),"0");
  await fallback.close();
  assert.deepEqual(errors,[]);
  console.log("PASS reduced motion, keyboard controls and WebGL fallback");
} finally {
  await browser.close();
}
