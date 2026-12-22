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
  assert.equal(await page.locator("h1").count(),1);
  assert.equal(await page.locator("[data-scene][aria-labelledby]").count(),5);
  await page.getByLabel("Email",{exact:true}).waitFor();
  await page.getByLabel("Password",{exact:true}).waitFor();
  return page;
}

async function progress(page,name,p) {
  const track = page.locator('[data-scene="'+name+'"]');
  await track.evaluate((el,amount) => {
    const h = innerHeight * (el.nextElementSibling.hasAttribute("data-over") ? 2 : 1);
    scrollBy(0, el.getBoundingClientRect().top + amount*(el.offsetHeight-h));
  },p);
  await page.waitForFunction(([scene,amount]) => {
    const value = document.querySelector('[data-scene="'+scene+'"]').style.getPropertyValue("--p");
    return value && Math.abs(Number(value) - amount) < .002;
  },[name,p]);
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
  assert.equal(await page.locator(".dz__stage").first().evaluate(el => getComputedStyle(el).position),"sticky");
  await progress(page,"hero",.5);
  await page.evaluate(()=>scrollTo(0,innerHeight*1.5));
  await page.waitForFunction(()=>Number(document.querySelector("#start").style.getPropertyValue("--next"))===.5);
  assert.equal(await page.locator("#sign-in input").first().isVisible(),false);
  await progress(page,"layers",.9);
  assert.equal(await page.locator(".plane").count(),5);
  await progress(page,"pages",.98);
  assert.equal(await page.locator(".page-stack li").count(),4);
  await page.getByRole("link",{name:"Consent receipt",exact:true}).click();
  await page.waitForURL("**/login#receipt");
  await page.waitForFunction(()=>document.querySelector("[data-temperature]").textContent==="6500 K");
  await progress(page,"light",.9);
  assert.equal(await page.locator("[data-temperature]").textContent(),"2700 K");
  for (const p of [.1,.25,.42,.6,.82,.9]) {
    await progress(page,"stats",p);
    assert.ok(await page.locator(".flight li").evaluateAll(items => {
      const visible=items.filter(item => Number(getComputedStyle(item).opacity)>.01)
        .map(item=> item.getBoundingClientRect()).sort((a,b)=>a.left-b.left);
      return visible.length<=2 && visible.every((box,i)=>!i || box.left >= visible[i-1].right);
    }));
  }
  await page.getByRole("link",{name:"Activity",exact:true}).click();
  await page.waitForURL("**/login#activity");
  await page.locator(".example").scrollIntoViewIfNeeded();
  await page.waitForFunction(()=>window.draws>2 && window.grains===26000);
  const posted = [];
  page.on("request", req => { if (req.method() === "POST") posted.push(req.url()); });
  await counts(page,[120,72,30,18]);
  assert.equal(await page.getByRole("slider").count(),0);
  assert.equal(await page.locator(".flow-context strong").textContent(),"Qualification check");
  await page.getByRole("checkbox",{name:"Include pending"}).uncheck();
  await counts(page,[90,72,0,18]);
  await page.getByRole("button",{name:"Next example"}).click();
  await counts(page,[160,144,0,16]);
  assert.equal(await page.locator(".flow-context strong").textContent(),"Patient registration");
  const receipt = page.getByRole("button",{name:"Flip sample consent receipt"});
  assert.deepEqual(await page.locator(".receipt-copy li b").allTextContents(),["144","0","16"]);
  assert.equal(await receipt.locator("strong").textContent(),"Willow Clinic");
  await receipt.press("Space");
  assert.equal(await receipt.getAttribute("aria-pressed"),"true");
  assert.match(await receipt.locator("#sample-back").textContent(),/Patient registration/);
  await receipt.press("Enter");
  assert.equal(await receipt.getAttribute("aria-pressed"),"false");
  await page.getByRole("combobox",{name:"Month"}).selectOption({label:"June"});
  assert.match(await page.locator(".chart [role=status]").textContent(),/Approved 20/);
  await page.locator(".column").first().hover();
  assert.match(await page.locator(".chart [role=status]").textContent(),/Approved 18/);
  assert.deepEqual(posted,[]);
  await page.locator(".access-close a").first().click();
  await page.waitForURL("**/login#start");
  await page.getByRole("button",{name:"Show password"}).click();
  assert.equal(await page.getByLabel("Password",{exact:true}).getAttribute("type"),"text");
  await page.getByRole("button",{name:"Hide password"}).click();

  await page.route("**/auth/login",route=>route.fulfill({status:401,json:{error:"Check your email and password and try again."}}));
  await page.getByLabel("Email",{exact:true}).fill("test@example.invalid");
  await page.getByLabel("Password",{exact:true}).fill("invalid");
  await page.getByRole("button",{name:"Sign in",exact:true}).click();
  await page.getByRole("alert").waitFor();
  await page.unroute("**/auth/login");
  for (const [width,height] of [[1440,900],[1024,768],[820,768],[768,1024],[430,932],[390,844],[360,740],[320,568],[568,320],[852,393]]) {
    await page.setViewportSize({width,height});
    await page.evaluate(()=>scrollTo(0,0));
    await page.getByLabel("Email",{exact:true}).waitFor();
    assert.ok(await page.evaluate(()=>document.querySelector(".access-links").getBoundingClientRect().bottom <
        document.querySelector(".hero-object .reader").getBoundingClientRect().top),
      "Account links overlap the sample receipt at "+width+"x"+height);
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
  await page.evaluate(()=>scrollTo(0,0));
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
  assert.ok(await slow.locator(".dz__stage").evaluateAll(stages => stages.every(el=>getComputedStyle(el).position==="static")));
  assert.equal(await slow.locator("[data-temperature]").textContent(),"2700 K");
  await slow.locator("canvas").scrollIntoViewIfNeeded();
  await slow.waitForFunction(()=>window.draws>0);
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
  await fallback.locator("canvas").scrollIntoViewIfNeeded();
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
