import { useState } from "react";
import { Link } from "react-router-dom";

const names = ["Approved", "Pending", "Rejected"];
const months = ["April","May","June","July","August","September","October","November","December","January","February","March"];
const samples = [
  [18,6,4],[23,7,5],[20,9,3],[29,9,6],[33,10,5],[27,8,4],
  [37,10,7],[42,13,6],[32,10,7],[47,12,9],[41,14,7],[52,15,9],
];

function Receipt({ example, values }) {
  const [flipped, setFlipped] = useState(false);
  return <div className="receipt-example">
    <div className="receipt-copy">
      <h3>Consent receipt</h3>
      <p>Turn the receipt over to see the approved fields.</p>
      <p className="meter-title">{example.institution} · {values[0]} sample requests</p>
      <div className="meter" aria-hidden="true">
        {names.map((name,i) => <i key={name} className={name.toLowerCase()} style={{flex:values[i+1]}} />)}
      </div>
      <ul>{names.map((name,i) => <li key={name} className={name.toLowerCase()}>{name} <b>{values[i+1]}</b></li>)}</ul>
    </div>
    <button type="button" className="receipt-preview" aria-label="Flip sample consent receipt" aria-describedby={flipped ? "sample-back" : "sample-front"}
      aria-pressed={flipped} onClick={() => setFlipped(!flipped)}>
      <span className="receipt-inner">
        <span className="face" id="sample-front" aria-hidden={flipped}>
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
  </div>;
}

function ActivityExample() {
  const [active,setActive] = useState(11);
  return <section className="activity-example" aria-label="Sample activity">
    <h2>A year of requests.</h2>
    <div className="chart">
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

export default function ConsentGuide({ example, values, children }) {
  return <div className="guide">
    <section id="examples" aria-labelledby="examples-title">
      <h2 id="examples-title">Explore a sample request.</h2>
      <p>Switch between examples to see how the purpose and permissions change.</p>
      <div className="examples">
        {children}
        <Receipt example={example} values={values} />
      </div>
      <ActivityExample />
    </section>
    <section id="accounts" aria-labelledby="accounts-title">
      <h2 id="accounts-title">Get started with DEPA.</h2>
      <div className="account-paths">
        <Link to="/register"><strong>Personal account</strong><span>Review requests and manage access to your data.</span><b>Create account ↗</b></Link>
        <a href="#start" className="current-path"><strong>Existing account</strong><span>Continue to your own DEPA workspace.</span><b>Sign in ↑</b></a>
        <Link to="/signup"><strong>Institution</strong><span>Apply to request access with consent.</span><b>Apply now ↗</b></Link>
      </div>
    </section>
    <footer className="access-close">
      <span>DEPA Consent Manager</span><span>All examples use sample data.</span><a href="#start">Back to top ↑</a>
    </footer>
  </div>;
}
