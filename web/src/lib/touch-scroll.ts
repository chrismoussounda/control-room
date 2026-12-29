const glideSlowsBy = 0.95;
const slowestGlide = 0.05;
const frame = 16;
const heldStill = 80;

// xterm.js scrolls for a wheel only. Calls scroll with the rows a finger moved over, more than 0 towards
// the end, and goes on for a while when the finger leaves in a movement.
export function watchTouchScroll(
  element: HTMLElement,
  rowHeight: () => number,
  scroll: (rows: number, at: { x: number; y: number }) => void,
): { dispose(): void } {
  const listening = new AbortController();
  const { signal } = listening;
  let last: { x: number; y: number; time: number } | undefined;
  let speed = 0;
  let rest = 0;
  let glide: number | undefined;

  function move(distance: number, at: { x: number; y: number }) {
    rest += distance / rowHeight();
    const rows = Math.trunc(rest);
    if (rows === 0) return;
    rest -= rows;
    scroll(rows, at);
  }

  function stop() {
    if (glide !== undefined) cancelAnimationFrame(glide);
    glide = undefined;
  }

  element.addEventListener(
    "touchstart",
    (event) => {
      stop();
      speed = 0;
      rest = 0;
      const [touch] = event.touches;
      last =
        event.touches.length === 1
          ? { x: touch.clientX, y: touch.clientY, time: event.timeStamp }
          : undefined;
    },
    { signal, passive: true },
  );
  element.addEventListener(
    "touchmove",
    (event) => {
      if (!last) return;
      event.preventDefault();
      const [touch] = event.touches;
      const distance = last.y - touch.clientY;
      const time = Math.max(event.timeStamp - last.time, 1);
      speed = 0.6 * speed + 0.4 * (distance / time);
      last = { x: touch.clientX, y: touch.clientY, time: event.timeStamp };
      move(distance, last);
    },
    { signal, passive: false },
  );
  element.addEventListener(
    "touchend",
    (event) => {
      const at = last;
      last = undefined;
      if (!at || event.timeStamp - at.time > heldStill) return;
      const step = () => {
        speed *= glideSlowsBy;
        if (Math.abs(speed) < slowestGlide) return;
        move(speed * frame, at);
        glide = requestAnimationFrame(step);
      };
      step();
    },
    { signal },
  );
  element.addEventListener("touchcancel", () => (last = undefined), { signal });

  return {
    dispose() {
      stop();
      listening.abort();
    },
  };
}
