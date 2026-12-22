const clamp = n => Math.max(0, Math.min(1, n));
const mounts = new WeakMap();

function mount(root) {
  mounts.get(root)?.();
  const scenes = [...root.querySelectorAll("[data-scene]")];
  const light = root.querySelector("[data-temperature]");
  const motion = window.matchMedia("(prefers-reduced-motion: reduce)");
  let frame = 0;

  function write(scene, key, value) {
    const next = String(value);
    if (scene.style.getPropertyValue(key) !== next) scene.style.setProperty(key, next);
  }

  function render() {
    frame = 0;
    const still = motion.matches;
    const vh = window.innerHeight;
    // Read all track geometry before changing any styles. The outgoing stage
    // holds its final pose for the last viewport while the next sheet enters.
    const boxes = scenes.map(scene => scene.getBoundingClientRect());
    const enter = boxes.map(box => still ? 1 : clamp(1 - box.top / vh));
    scenes.forEach((scene, index) => {
      const over = scenes[index+1]?.hasAttribute("data-over");
      const {top, height} = boxes[index];
      const distance = height - vh * (over ? 2 : 1);
      const progress = still || distance <= 0 ? 1 : clamp(-top / distance);
      write(scene, "--p", progress);
      write(scene, "--enter", enter[index]);
      write(scene, "--next", over && !still ? enter[index+1] : 0);
      if (scene.dataset.scene === "light" && light) {
        const temperature = (65 - Math.round(38 * clamp(progress * 1.5))) * 100 + " K";
        if (light.textContent !== temperature) light.textContent = temperature;
      }
    });
  }

  function schedule() {
    if (!frame) frame = requestAnimationFrame(render);
  }
  function onScroll() {
    if (!motion.matches) schedule();
  }
  function dispose() {
    cancelAnimationFrame(frame);
    window.removeEventListener("scroll", onScroll);
    window.removeEventListener("resize", schedule);
    motion.removeEventListener("change", schedule);
    if (mounts.get(root) === dispose) mounts.delete(root);
  }
  mounts.set(root, dispose);
  window.addEventListener("scroll", onScroll, {passive:true});
  window.addEventListener("resize", schedule);
  motion.addEventListener("change", schedule);
  render();
  return dispose;
}

export const DepthScroll = { mount };
window.DepthScroll = DepthScroll;
