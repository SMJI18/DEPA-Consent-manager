import vertex from "./streams.vert?raw";
import fragment from "./streams.frag?raw";

function points(count) {
  const data = new Float32Array(count * 4);
  for (let i = 0; i < data.length; i += 4) {
    data[i] = Math.random();
    data[i+1] = Math.random();
    data[i+2] = Math.sqrt(-2 * Math.log(1 - Math.random())) * Math.cos(Math.random() * 2 * Math.PI);
    data[i+3] = Math.random();
  }
  return data;
}

function renderer(canvas) {
  const gl = canvas.getContext("webgl", { alpha: true, antialias: false, depth: false });
  if (!gl) return null;
  const program = gl.createProgram();
  for (const [type, source] of [[gl.VERTEX_SHADER, vertex], [gl.FRAGMENT_SHADER, fragment]]) {
    const shader = gl.createShader(type);
    gl.shaderSource(shader, source);
    gl.compileShader(shader);
    gl.attachShader(program, shader);
    gl.deleteShader(shader);
  }
  gl.linkProgram(program);
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
    gl.deleteProgram(program);
    return null;
  }
  gl.useProgram(program);
  const buffer = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
  gl.bufferData(gl.ARRAY_BUFFER, points(26000), gl.STATIC_DRAW);
  const grain = gl.getAttribLocation(program, "grain");
  gl.enableVertexAttribArray(grain);
  gl.vertexAttribPointer(grain, 4, gl.FLOAT, false, 0, 0);
  gl.enable(gl.BLEND);
  gl.blendFunc(gl.ONE, gl.ONE);
  gl.clearColor(0, 0, 0, 0);
  const anchors = ["origin","approved","pending","rejected"];
  const names = [...anchors,"viewport","cuts","time","packet","scale"];
  const u = Object.fromEntries(names.map(key => [key,gl.getUniformLocation(program,key)]));
  return {
    draw(cards, cuts, time, packet) {
      const rect = canvas.getBoundingClientRect();
      if (!rect.width || !rect.height) return;
      const scale = Math.min(2, window.devicePixelRatio || 1);
      const w = Math.round(rect.width * scale), h = Math.round(rect.height * scale);
      if (w !== canvas.width || h !== canvas.height) {
        canvas.width = w;
        canvas.height = h;
        gl.viewport(0, 0, w, h);
      }
      gl.clear(gl.COLOR_BUFFER_BIT);
      gl.uniform2f(u.viewport, rect.width, rect.height);
      cards.forEach((card, index) => {
        const box = card.getBoundingClientRect();
        gl.uniform2f(u[anchors[index]], (index ? box.left : box.right) - rect.left,
          box.top + box.height / 2 - rect.top);
      });
      gl.uniform2fv(u.cuts, cuts);
      gl.uniform1f(u.scale, scale);
      gl.uniform1f(u.time, time);
      gl.uniform1f(u.packet, packet);
      gl.drawArrays(gl.POINTS, 0, window.innerWidth <= 640 ? 9000 : 26000);
    },
    dispose() {
      gl.deleteBuffer(buffer);
      gl.deleteProgram(program);
    }
  };
}

// The example runs locally. Keep animation frames and rounded counts outside React's render loop.
export function mountStreams(stage, initial) {
  const canvas = stage.querySelector("canvas");
  const cards = [...stage.querySelectorAll("[data-channel]")];
  const numbers = cards.map(card => card.querySelector("strong"));
  const reduced = matchMedia("(prefers-reduced-motion: reduce)");
  let gpu = renderer(canvas);
  const current = [...initial];
  const cuts = [initial[1]/initial[0], (initial[1]+initial[2])/initial[0]];
  let target = initial, frame, last = 0, time = 0, flight = -1, visible = true;

  function paint(now) {
    frame = 0;
    if (!visible || document.hidden) return;
    const dt = Math.min(.06, (now - last) / 1000);
    last = now;
    const still = reduced.matches;
    if (!still) time += dt;
    const mix = still ? 1 : 1 - Math.exp(-6 * dt);
    cuts[0] += (target[1]/target[0] - cuts[0]) * mix;
    cuts[1] += ((target[1]+target[2])/target[0] - cuts[1]) * mix;
    const packet = flight < 0 || still ? -1 : (now - flight) / 1300;
    if (flight >= 0 && (packet >= 1 || still)) {
      flight = -1;
      if (!still) cards.slice(1).forEach((card, i) => {
        card.animate([{scale:1},{scale:1.065},{scale:.983},{scale:1.008},{scale:1}],
          {duration:520, delay:i*75, easing:"ease-out"});
      });
    }
    let counting = false;
    current.forEach((value, i) => {
      if (i && flight >= 0) return;
      const gap = target[i] - value;
      current[i] = still || Math.abs(gap) < .1 ? target[i] : value + gap * (1 - Math.pow(.86, dt*60));
      const next = String(Math.round(current[i]));
      if (numbers[i].textContent !== next) numbers[i].textContent = next;
      counting ||= current[i] !== target[i];
    });
    if (gpu) gpu.draw(cards, cuts, time, packet);
    else drawFallback();
    if (!still && (gpu || counting || flight >= 0)) request();
  }
  function request() {
    if (!frame) frame = requestAnimationFrame(paint);
  }
  function drawFallback() {
    const rect = stage.getBoundingClientRect();
    const start = cards[0].getBoundingClientRect();
    const x = start.right - rect.left, y = start.top + start.height/2 - rect.top;
    stage.querySelectorAll(".stream-fallback path").forEach((path,i) => {
      const end = cards[i+1].getBoundingClientRect();
      const ex = end.left - rect.left, ey = end.top + end.height/2 - rect.top;
      const mid = (x + ex) / 2;
      path.setAttribute("d", "M"+x+","+y+" C"+mid+","+y+" "+mid+","+ey+" "+ex+","+ey);
      path.setAttribute("stroke-width", 14 * Math.sqrt(target[i+1]/target[0]));
    });
  }
  function lost(event) {
    event.preventDefault();
    gpu = null;
    request();
  }
  function restored() {
    gpu = renderer(canvas);
    if (gpu) stage.querySelectorAll(".stream-fallback path").forEach(path => path.removeAttribute("d"));
    request();
  }
  const resize = new ResizeObserver(request);
  resize.observe(stage);
  cards.forEach(card => resize.observe(card));
  const view = new IntersectionObserver(([entry]) => {
    visible = entry.isIntersecting;
    if (visible) request();
  });
  view.observe(stage);
  reduced.addEventListener("change", request);
  document.addEventListener("visibilitychange", request);
  canvas.addEventListener("webglcontextlost", lost);
  canvas.addEventListener("webglcontextrestored", restored);
  request();
  return {
    update(values) {
      // Filtering out pending requests should update immediately, without replaying the example.
      flight = values[1] !== target[1] || values[3] !== target[3] ? performance.now() : -1;
      target = values;
      request();
    },
    dispose() {
      cancelAnimationFrame(frame);
      resize.disconnect();
      view.disconnect();
      reduced.removeEventListener("change", request);
      document.removeEventListener("visibilitychange", request);
      canvas.removeEventListener("webglcontextlost", lost);
      canvas.removeEventListener("webglcontextrestored", restored);
      gpu?.dispose();
    }
  };
}
