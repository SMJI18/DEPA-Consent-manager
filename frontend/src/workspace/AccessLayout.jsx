import { useEffect, useMemo, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { mountStreams } from "./streams.mjs";
import ConsentGuide from "./ConsentGuide";

const paths = {
  shield: "M12 2 3 5.5V11c0 5.6 5.4 9.5 9 11 3.6-1.5 9-5.4 9-11V5.5L12 2ZM8 11.5l2.7 2.7L16.5 8",
  layers: "m12 3 10 5-10 5L2 8l10-5Zm-10 9 10 5 10-5M2 16l10 5 10-5",
  college: "m2 9 10-5 10 5-10 5L2 9Zm4 2v6q6 5 12 0v-6m4-2v7",
  clinic: "M9 3h6v6h6v6h-6v6H9v-6H3V9h6Z",
  employer: "M4 7h16a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V9a2 2 0 0 1 2-2Zm4 0V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v3M2 12q10 4 20 0m-10 1v3",
  home: "M2 11 12 3l10 8M5 9v12h5v-7h4v7h5V9",
  approved: "M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0ZM7.5 12l3 3 6-6",
  pending: "M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0ZM12 6v6l4 2",
  rejected: "M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0ZM9 9l6 6m0-6-6 6",
  replay: "M20 10a8.2 8.2 0 1 0-.6 6M20 4v6h-6",
  arrow: "M5 12h14m-6-6 6 6-6 6",
  outward: "M5 19 19 5H6m13 0v13",
  menu: "M3 6h18M3 12h18M3 18h18",
  close: "M5 5l14 14M19 5 5 19",
};
export function Glyph({ name }) {
  return <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8"
    strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d={paths[name]} /></svg>;
}

export function Brand() {
  return <Link className="brand" to="/" aria-label="DEPA Consent Manager"><span className="brand-mark"><Glyph name="shield" /></span>
    <span>DEPA<b>.</b><small>Consent Manager</small></span></Link>;
}

let pattern;
function guilloche() {
  if (pattern) return pattern;
  const curves = [];
  for (let j = 0; j < 18; j++) {
    for (let i = 0; i < 900; i++) {
      const a = i * Math.PI / 450;
      const r = 58 + 26 * Math.sin(12*a + .349*j) * Math.cos(5*a - .21*j) + 9 * Math.sin(31*a + j);
      curves.push((i ? "L" : "M") + (r*Math.cos(a)).toFixed(2) + " " + (r*Math.sin(a)).toFixed(2));
    }
    curves.push("Z");
  }
  pattern = curves.join("");
  return pattern;
}

function Artwork() {
  return <>
    <svg aria-hidden="true" className="pattern-defs" width="0" height="0">
      <defs>
        <path id="depa-lines" d={guilloche()} fill="none" stroke="currentColor" strokeWidth=".12" />
        <filter id="depa-noise">
          <feTurbulence type="fractalNoise" baseFrequency=".88" numOctaves="3" stitchTiles="stitch" />
        </filter>
      </defs>
    </svg>
    <svg aria-hidden="true" className="grain" width="100%" height="100%">
      <rect width="100%" height="100%" filter="url(#depa-noise)" />
    </svg>
    <svg aria-hidden="true" className="rosette" viewBox="-96 -96 192 192"><use href="#depa-lines" /></svg>
  </>;
}

const statuses = ["Approved", "Pending", "Rejected"];
const examples = [
  { icon:"college", institution:"Westbridge College", purpose:"Qualification check",
    fields:"Degree and graduation year", id:"0248", approved:72, pending:30, rejected:18 },
  { icon:"clinic", institution:"Willow Clinic", purpose:"Patient registration",
    fields:"Name and date of birth", id:"0381", approved:144, pending:40, rejected:16 },
  { icon:"employer", institution:"Cedar Studio", purpose:"Reference check",
    fields:"Job title and employment dates", id:"0415", approved:36, pending:32, rejected:12 },
  { icon:"home", institution:"Elm Housing", purpose:"Address verification",
    fields:"Name and current address", id:"0537", approved:96, pending:32, rejected:32 },
];
function counts({ approved, pending, rejected }, includePending) {
  const waiting = includePending ? pending : 0;
  return [approved + waiting + rejected, approved, waiting, rejected];
}
const initial = counts(examples[0], true);

function RequestFlow({ example, values, onPendingChange, onNext }) {
  const stage = useRef(null);
  const streams = useRef(null);

  useEffect(() => {
    const animation = mountStreams(stage.current, initial);
    streams.current = animation;
    return () => animation.dispose();
  }, []);
  useEffect(() => streams.current.update(values), [values]);

  return <section className="example" aria-label="Interactive example of consent requests">
    <div className="flow" ref={stage}>
      <canvas aria-hidden="true" />
      <svg className="stream-fallback" aria-hidden="true" width="100%" height="100%" fill="none">
        {statuses.map(name => <path key={name} className={name.toLowerCase()} stroke="currentColor" />)}
      </svg>
      <div className="glass lit source" data-channel="requests">
        <span className="stack-icon"><Glyph name="layers" /></span>
        <strong>{initial[0]}</strong>
        <span>Sample requests</span>
      </div>
      {statuses.map((name,i) => <div key={name} className={"glass lit outcome "+name.toLowerCase()} data-channel={name}>
        <span className="outcome-title"><Glyph name={name.toLowerCase()} />{name}</span>
        <div><strong>{initial[i+1]}</strong><span>{values[i+1]*100/values[0]}%</span></div>
      </div>)}
    </div>
    <div className="flow-tools glass">
      <div className="flow-context">
        <Glyph name={example.icon} />
        <div><strong>{example.purpose}</strong><small>{example.institution}</small></div>
      </div>
      <label className="switch"><input type="checkbox" checked={values[2] > 0} onChange={event => onPendingChange(event.target.checked)} />
        Include pending</label>
      <button type="button" className="pill secondary" onClick={onNext}>
        <Glyph name="replay" />Next example
      </button>
    </div>
    <span className="visually-hidden" role="status">{example.institution}, {example.purpose}. {values[0]} sample requests, {values[1]} approved,
      {" "}{values[2]} pending, {values[3]} rejected</span>
  </section>;
}

function AccessBar({ login }) {
  const [open,setOpen] = useState(false);
  const toggle = useRef(null);
  function dismiss(event) {
    if (event.key !== "Escape" || !open) return;
    setOpen(false);
    toggle.current.focus();
  }
  return <header className="access-bar" onKeyDown={dismiss} onBlur={event => {
    if (!event.currentTarget.contains(event.relatedTarget)) setOpen(false);
  }}>
    <Brand />
    {login && <>
      <button type="button" className="menu-toggle" ref={toggle} aria-expanded={open} aria-controls="access-nav"
        aria-label="About DEPA" onClick={() => setOpen(!open)}><Glyph name={open ? "close" : "menu"} /></button>
      <nav id="access-nav" aria-label="About DEPA" onClick={() => setOpen(false)}>
        <a href="#how">How it works</a>
        <a href="#receipt">Consent receipt</a>
        <a href="#activity">Activity</a>
      </nav>
      <Link className="pill primary" to="/signup">Register an institution <Glyph name="outward" /></Link>
    </>}
  </header>;
}

function highlight(event) {
  const panel = event.target.closest(".lit, .magnetic");
  if (!panel || event.pointerType === "touch") return;
  const box = panel.getBoundingClientRect();
  panel.style.setProperty("--x", (event.clientX - box.left) + "px");
  panel.style.setProperty("--y", (event.clientY - box.top) + "px");
}

export default function AccessLayout({ children, login = false }) {
  const root = useRef(null);
  const [index,setIndex] = useState(0);
  const [includePending,setIncludePending] = useState(true);
  const example = examples[index];
  const values = useMemo(() => counts(example, includePending), [example, includePending]);
  useEffect(() => {
    if (!location.hash) window.scrollTo(0,0);
    const observer = new IntersectionObserver(entries => {
      entries.forEach(entry => {
        if (!entry.isIntersecting) return;
        entry.target.classList.add("in-view");
        observer.unobserve(entry.target);
      });
    }, { threshold:.08 });
    root.current.querySelectorAll(".reveal").forEach(node => observer.observe(node));
    return () => observer.disconnect();
  }, []);
  return <main className={"access "+(login ? "landing" : "account-entry")} ref={root} onPointerMove={highlight}>
    <Artwork />
    <AccessBar login={login} />
    {login ? <>
      <div className="access-hero wrap" id="start">
        <section className="intro">
          <p className="eyebrow">Consent Manager</p>
          <h1><span><span>Your data.</span></span> <span><span>Your choice.</span></span></h1>
          <p className="lead">See who’s asking for your data, choose what to share and revoke access at any time.</p>
          <div id="sign-in" className="entry">{children}</div>
        </section>
        <RequestFlow example={example} values={values} onPendingChange={setIncludePending}
          onNext={() => setIndex(i => (i+1) % examples.length)} />
      </div>
      <ConsentGuide example={example} values={values} />
    </> : <section className="entry glass lit">{children}</section>}
  </main>;
}
