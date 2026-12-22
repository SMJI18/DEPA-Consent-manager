import { memo } from "react";

// Each ridge is a set of engraved contours, printed once on the sample receipt.
function ridge(index, lines) {
  const paths = [];
  for (let j = 0; j < lines; j++) {
    const row = [];
    for (let x = 0; x <= 720; x += 3) {
      const u = x / 720;
      const y = 87 + index * 26 + j * (2.1 + .3 * index)
        + 25 * Math.sin(5*u + 2.23*index + j*.025)
        + 16 * Math.sin(12*u + index*1.3 - j*.04)
        + (8 * Math.cos(24*u + index) + 5 * Math.sin(63*u + index)
        + 2 * Math.sin(x*.41) + Math.sin(x*3.4)) * Math.exp(-j*.15);
      row.push(x + "," + y.toFixed(1));
    }
    paths.push("M" + row.join(" "));
  }
  return { edge:paths[0] + " V270 H0 Z", lines:paths.join("") };
}

const hills = [32,28,25,24,22,21].map((lines,i) => ridge(i,lines));

export function Landscape() {
  return <svg aria-hidden="true" className="paper-landscape" viewBox="0 0 720 258" preserveAspectRatio="none">
    <circle cx="474" cy="69" r="41" fill="#faf9f5" />
    <path d="M300 40q7-2 11 4q4-8 11-8M335 28q4-1 7 3q2-5 7-6M274 59q5-1 8 4q3-5 8-6"
      fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" />
    {hills.map(({edge,lines},i) => <g key={i}>
      <path d={edge} fill="var(--paper)" />
      <path d={edge} fill="currentColor" opacity={i*i*.017} />
      <path d={lines} stroke="currentColor" fill="none" strokeWidth={.68+i*.18} opacity={.44+.1*i} />
    </g>)}
  </svg>;
}

export const Paper = memo(function Paper({ example }) {
  return <div className="paper-page" aria-hidden="true">
    <div className="paper-head"><b>DEPA.</b><span>Consent receipt</span><span>№ {example.id}</span></div>
    <Landscape />
    <div className="page-body">
      <small>Sample record</small>
      <strong>{example.institution}</strong>
      <p>You granted access to the following information for {example.purpose.toLowerCase()}.</p>
      <dl>
        <div><dt>Shared fields</dt><dd>{example.fields}</dd></div>
        <div><dt>Access</dt><dd>Read only</dd></div>
        <div><dt>Duration</dt><dd>30 days</dd></div>
      </dl>
    </div>
    <div className="paper-foot"><b>✓ Approved</b><span>01 / 01</span></div>
  </div>;
});

export function Device({ example }) {
  return <div className="reader" aria-hidden="true">
    <div className="reader-screen"><Paper example={example} /></div>
  </div>;
}

const layers = ["Institution","Purpose","Data fields","Permissions","Duration"];
export function RequestLayers({ example }) {
  return <div className="assembly" aria-hidden="true">
    <div className="exploded">
      {layers.map((name,i) => <div key={name} className={"plane layer-"+i} style={{"--i":i}}>
        {i === 1 && <div className="cells"><i /><i /><i /><i /></div>}
        {i === 2 && <Paper example={example} />}
        <span className="leader">{name}</span>
      </div>)}
    </div>
  </div>;
}
