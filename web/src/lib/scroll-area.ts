export interface ScrollArea {
  height: () => number;
  end: () => number;
  scrollTo: (top: number) => void;
  scrollBy: (distance: number) => void;
  watch: (on: { scroll: () => void; resize: () => void }) => () => void;
}

function listen(
  target: Window | HTMLElement,
  scroll: () => void,
  resize: () => void,
) {
  target.addEventListener("scroll", scroll, { passive: true });
  // Opening a tool call makes the page higher without a scroll; the event does not bubble.
  target.addEventListener("toggle", scroll, true);
  // A font that arrives late wraps the lines again, without a scroll or a resize.
  document.fonts.addEventListener("loadingdone", resize);
  return () => {
    target.removeEventListener("scroll", scroll);
    target.removeEventListener("toggle", scroll, true);
    document.fonts.removeEventListener("loadingdone", resize);
  };
}

export const windowArea: ScrollArea = {
  height: () => document.documentElement.scrollHeight,
  end: () => window.scrollY + window.innerHeight,
  scrollTo: (top) => window.scrollTo(0, top),
  scrollBy: (distance) => window.scrollBy(0, distance),
  watch({ scroll, resize }) {
    const stop = listen(window, scroll, resize);
    window.addEventListener("resize", resize);
    return () => {
      stop();
      window.removeEventListener("resize", resize);
    };
  },
};

export const elementArea = (element: HTMLElement): ScrollArea => ({
  height: () => element.scrollHeight,
  end: () => element.scrollTop + element.clientHeight,
  scrollTo: (top) => {
    element.scrollTop = top;
  },
  scrollBy: (distance) => {
    element.scrollTop += distance;
  },
  watch({ scroll, resize }) {
    const stop = listen(element, scroll, resize);
    const observer = new ResizeObserver(resize);
    observer.observe(element);
    return () => {
      stop();
      observer.disconnect();
    };
  },
});
