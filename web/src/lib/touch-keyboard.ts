const leastHeight = 120;

// Put away with the phone's own button, the keyboard leaves its field focused, and the next touch of
// any button would open it again.
export function blurWithKeyboard(field: HTMLElement) {
  let { innerWidth, innerHeight } = window;

  const resized = () => {
    const grown = window.innerHeight - innerHeight;
    if (window.innerWidth === innerWidth && grown > leastHeight) field.blur();
    ({ innerWidth, innerHeight } = window);
  };
  window.addEventListener("resize", resized);

  return {
    dispose: () => window.removeEventListener("resize", resized),
  };
}
