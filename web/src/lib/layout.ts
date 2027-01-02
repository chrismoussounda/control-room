// Tailwind's md breakpoint: below it the page is laid out for a phone.
const phoneQuery = "(max-width: 767.98px)";
const deskQuery = "(min-width: 1024px)";

// jsdom has no matchMedia.
export const phoneLayoutQuery = (): MediaQueryList | undefined =>
  window.matchMedia?.(phoneQuery);

export const deskLayoutQuery = (): MediaQueryList | undefined =>
  window.matchMedia?.(deskQuery);

export const onTouchScreen = () =>
  window.matchMedia?.("(pointer: coarse)").matches ?? false;
