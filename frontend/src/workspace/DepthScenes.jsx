import { Device, RequestLayers } from "./PaperDevice";

function Scene({ name, id, height, over = false, children }) {
  return <section id={id} data-scene={name} data-over={over ? "" : undefined}
    aria-labelledby={id+"-title"} style={{ height:height+"vh" }}>
    <div className="dz__stage"><div className="dz__inner">{children}</div></div>
  </section>;
}

const steps = [
  ["Review the request", "Check who is asking for access and why they need it."],
  ["Choose the fields", "Approve only the fields you want to share, or reject the request."],
  ["Check the dates", "Review how long the institution can use each field before you agree."],
  ["Revoke access", "Open a grant in your workspace to stop future access before it expires."],
];

function StepPreview({ index, example }) {
  const fields = example.fields.split(" and ");
  return <div className={"page-demo mock-"+index} aria-hidden="true">
    {index === 0 && <div className="note-page">
      <small>Request № {example.id}</small><strong>{example.institution}</strong>
      <span>{example.purpose}</span>
      <svg viewBox="0 0 200 16" fill="none"><path d="M4 12 Q68 2 161 5 T176 8 L122 13" stroke="currentColor" strokeWidth="1.7" /></svg>
    </div>}
    {index === 1 && [fields[0],fields[1],"Phone number","Postal code"].map((field,i) =>
      <span key={field}><b>{i<2 ? "✓" : ""}</b>{field}</span>)}
    {index === 2 && <div className="mini-month">
      <strong>June</strong><div>{[..."MTWTFSS"].map((day,i) => <b key={i}>{day}</b>)}
      {Array.from({length:30},(_,i) => <span key={i}>{i+1}</span>)}</div>
    </div>}
    {index === 3 && <div className="grant-ring"><strong>26</strong><span>days left</span></div>}
  </div>;
}

export default function DepthScenes({ example, values, children }) {
  const stats = [
    [values[0],"Sample requests"],[values[1],"Approved"],[values[2],"Pending"],
    [values[3],"Rejected"],[values[1]*100/values[0]+"%","Approval rate"],["30 days","Sample access period"],
  ];
  return <>
    <Scene name="hero" id="start" height={300}>
      <div className="intro">
        <p className="product-name">DEPA Consent Manager</p>
        <h1 id="start-title">Your data. Your choice.</h1>
        <p className="lead">Choose what you share, who can use it and for how long.</p>
        <div className="entry" id="sign-in">{children}</div>
      </div>
      <div className="hero-object"><Device example={example} /></div>
    </Scene>
    <Scene name="layers" id="layers" height={340} over>
      <div className="layer-copy">
        <h2 id="layers-title">Five parts to every request.</h2>
        <p>See which institution wants your data, why it needs it, which fields it wants, what it can do with them and when access ends.</p>
      </div>
      <RequestLayers example={example} />
    </Scene>
    <Scene name="pages" id="how" height={420} over>
      <h2 id="how-title">How consent works.</h2>
      <ol className="page-stack">
        {steps.map(([title,body],i) => <li key={title} style={{"--i":i}}>
          <div className="page-copy"><span>0{i+1} / 04</span><h3>{title}</h3><p>{body}</p></div>
          <StepPreview index={i} example={example} />
        </li>)}
      </ol>
    </Scene>
    <Scene name="light" id="receipt" height={320} over>
      <div className="light-heading">
        <h2 id="receipt-title">Keep the receipt.</h2>
        <p>Look back at what you approved, whenever you need to.</p>
      </div>
      <div className="warm-zoom"><Device example={example} /></div>
      <span className="temperature" data-temperature="" aria-live="off">6500 K</span>
    </Scene>
    <Scene name="stats" id="activity" height={320}>
      <h2 id="activity-title">Sample activity at {example.institution}</h2>
      <ul className="flight">
        {stats.map(([n,description],i) => <li key={description} style={{"--i":i}}>
          <strong>{n}</strong><span>{description}</span>
        </li>)}
      </ul>
      <p className="end-note">Explore the sample requests below ↓</p>
    </Scene>
  </>;
}
