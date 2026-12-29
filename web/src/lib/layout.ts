// Tailwind's md breakpoint: below it the page is laid out for a phone.
const phoneQuery = "(max-width: 767.98px)";

export function phoneLayoutQuery(): MediaQueryList | undefined {
  // jsdom has no matchMedia.
  return window.matchMedia?.(phoneQuery);
}

export const onTouchScreen = () =>
  window.matchMedia?.("(pointer: coarse)").matches ?? false;
