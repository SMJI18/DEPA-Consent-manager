import { useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";

const names = ["Approved", "Pending", "Rejected"];
const months = ["April","May","June","July","August","September","October","November","December","January","February","March"];
const samples = [
  [18,6,4],[23,7,5],[20,9,3],[29,9,6],[33,10,5],[27,8,4],
  [37,10,7],[42,13,6],[32,10,7],[47,12,9],[41,14,7],[52,15,9],
];

function Features() {
  return <section className="wrap guide-section reveal features" id="how">
    <p className="eyebrow">How it works</p>
    <h2>From request to receipt.</h2>
    <div className="tiles">
      <article className="glass lit">
        <div className="mini steps" aria-hidden="true">
          {["Request","Review","Decide","Receipt"].map((step,i) => <span key={step} style={{"--i":i}}>{step}</span>)}
        </div>
        <h3>Review a request</h3>
        <p>Check which institution is asking, why it needs access and how long it will last.</p>
      </article>
      <article className="glass lit">
        <div className="mini" aria-hidden="true"><div className="slip"><b>Consent</b><i /><i /><i /></div></div>
        <h3>Choose what to share</h3>
        <p>Approve individual fields or reject the request. Your receipt lists the fields you approved.</p>
      </article>
      <article className="glass lit">
        <div className="mini" aria-hidden="true"><div className="duration"><span>26 / 30<small>days left</small></span></div></div>
        <h3>Manage ongoing access</h3>
        <p>Check when a grant expires or revoke it early from your workspace.</p>
      </article>
    </div>
  </section>;
}

function Receipt({ example, values }) {
  const [flipped, setFlipped] = useState(false);
  const card = useRef(null);
  useEffect(() => {
    const el = card.current;
    const reduced = matchMedia("(prefers-reduced-motion: reduce)");
    const x = {pos:8, to:8, v:0}, y = {pos:-16, to:-16, v:0};
    let frame, last;
    function tick(now) {
      const dt = Math.min((now-last)/1000, .032);
      last = now;
      for (const axis of [x,y]) {
        axis.v += (120*(axis.to-axis.pos) - 14*axis.v)*dt;
        axis.pos += axis.v * dt;
      }
      el.style.setProperty("--rx", x.pos+"deg");
      el.style.setProperty("--ry", y.pos+"deg");
      frame = [x,y].some(a => Math.abs(a.to-a.pos)+Math.abs(a.v)>.02) ? requestAnimationFrame(tick) : null;
    }
    function aim(event) {
      if (reduced.matches || event.pointerType === "touch") return;
      const box = el.getBoundingClientRect();
      const rest = event.type === "pointerleave";
      const u = rest ? .15 : (event.clientX-box.left)/box.width;
      const v = rest ? .2 : (event.clientY-box.top)/box.height;
      x.to = rest ? 8 : (0.5-v)*30;
      y.to = rest ? -16 : (u-0.5)*36;
      el.style.setProperty("--glare-x", u*100+"%");
      el.style.setProperty("--glare-y", v*100+"%");
      if (!frame) {
        last = performance.now();
        frame = requestAnimationFrame(tick);
      }
    }
    el.addEventListener("pointermove",aim);
    el.addEventListener("pointerleave",aim);
    return () => {
      cancelAnimationFrame(frame);
      el.removeEventListener("pointermove",aim);
      el.removeEventListener("pointerleave",aim);
    };
  }, []);
  return <section id="receipt" className="wrap guide-section reveal receipt-section">
    <div className="receipt-copy">
      <p className="eyebrow">Consent receipt</p>
      <h2>A record of your decision.</h2>
      <p>Turn over the sample receipt to see which fields the institution can use and for what purpose.</p>
      <p className="meter-title">{example.institution} · {values[0]} sample requests</p>
      <div className="meter" aria-hidden="true">
        {names.map((name,i) => <i key={name} className={name.toLowerCase()} style={{flex:values[i+1]}} />)}
      </div>
      <ul>{names.map((name,i) => <li key={name} className={name.toLowerCase()}>{name} <b>{values[i+1]}</b></li>)}</ul>
    </div>
    <button type="button" className="receipt-preview" aria-label="Flip sample consent receipt" aria-describedby={flipped ? "sample-back" : "sample-front"}
      aria-pressed={flipped} ref={card} onClick={() => setFlipped(!flipped)}>
      <span className="receipt-inner">
        <span className="face" id="sample-front" aria-hidden={flipped}>
          <svg aria-hidden="true" viewBox="-96 -96 192 192"><use href="#depa-lines" /></svg>
          <span>DEPA<b>.</b> <small>Sample receipt</small></span>
          <strong>{example.institution}</strong>
          <span className="serial">REQ &nbsp; {example.id} &nbsp; / &nbsp; 2026</span>
          <span><em>✓ Approved</em> <small>Turn over ↻</small></span>
        </span>
        <span className="face back" id="sample-back" aria-hidden={!flipped}>
          <span>DEPA<b>.</b> <small>Sample permissions</small></span>
          <span><small>Purpose</small>{example.purpose}</span>
          <span><small>Approved fields</small>{example.fields}</span>
          <span><small>Access period</small>30 days</span>
        </span>
      </span>
    </button>
  </section>;
}

function ActivityExample() {
  const [active,setActive] = useState(11);
  return <section id="activity" className="wrap guide-section reveal activity-example">
    <p className="eyebrow">Sample activity</p>
    <h2>A year of requests.</h2>
    <div className="chart glass lit">
      <div role="img" aria-label="Example requests by month from April to March. Approved, pending and rejected requests are stacked, with the most requests in March.">
        {samples.map((values,i) => <div key={months[i]} className={"column"+(active === i ? " current" : "")}
          style={{"--i":i}} onPointerEnter={() => setActive(i)} onClick={() => setActive(i)}>
          <div>{values.map((value,index) => <i className={names[index].toLowerCase()} key={index} style={{height:value*1.2+"%"}} />)}</div>
          <span>{months[i].slice(0,3)}</span>
        </div>)}
      </div>
      <div className="chart-legend">
        <select aria-label="Month" value={active} onChange={event=>setActive(Number(event.target.value))}>
          {months.map((month,i) => <option value={i} key={month}>{month}</option>)}
        </select>
        <p role="status">{samples[active].map((n,i) => <span key={i} className={names[i].toLowerCase()}>{names[i]} <b>{n}</b></span>)}</p>
      </div>
    </div>
  </section>;
}

export default function ConsentGuide({ example, values }) {
  return <>
    <Features />
    <Receipt example={example} values={values} />
    <ActivityExample />
    <footer className="wrap guide-section reveal access-close">
      <h2>You decide<br />who gets access.</h2>
      <div>
        <a className="magnetic pill primary" href="#start" onClick={() => document.querySelector("#sign-in input")?.focus({preventScroll:true})}>Sign in →</a>
        <Link className="magnetic pill secondary" to="/register">Create account</Link>
      </div>
      <p>DEPA Consent Manager · All examples on this page use sample data.</p>
    </footer>
  </>;
}
