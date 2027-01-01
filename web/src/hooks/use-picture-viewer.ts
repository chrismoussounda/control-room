import { createContext, useState, type TouchEvent } from "react";
import { flushSync } from "react-dom";
import type { PicturePlace } from "@/lib/pictures";

const swipeFrom = 50;
const zooms = [1, 1.5, 2, 3, 4];

export const OpenPicture = createContext<(place: PicturePlace) => void>(
  () => undefined,
);

export function usePictureViewer(pictures: PicturePlace[]) {
  // The place and not its number, which changes when older messages arrive.
  const [shown, setShown] = useState<PicturePlace>();
  const [zoom, setZoom] = useState(1);
  const [start, setStart] = useState<{ x: number; y: number }>();
  const at = pictures.findIndex(
    ({ message, index }) => message === shown?.message && index === shown.index,
  );
  const go = (step: -1 | 1) => {
    const next = pictures[at + step];
    if (at !== -1 && next) show(next);
  };
  function show(place: PicturePlace | undefined) {
    setShown(place);
    setZoom(1);
  }

  return {
    open: show,
    close: () => show(undefined),
    picture: pictures[at],
    number: at + 1,
    isFirst: at === 0,
    isLast: at === pictures.length - 1,
    go,
    zoom,
    isLeast: zoom === zooms[0],
    isMost: zoom === zooms.at(-1),
    zoomBy(step: -1 | 1, view: HTMLElement | null) {
      const next = zooms[zooms.indexOf(zoom) + step];
      if (!next || !view) return;
      const x = (view.scrollLeft + view.clientWidth / 2) / view.scrollWidth;
      const y = (view.scrollTop + view.clientHeight / 2) / view.scrollHeight;
      flushSync(() => setZoom(next));
      // What was in the middle stays there.
      view.scrollLeft = x * view.scrollWidth - view.clientWidth / 2;
      view.scrollTop = y * view.scrollHeight - view.clientHeight / 2;
    },
    swipe: {
      onTouchStart({ touches }: TouchEvent) {
        const touch = touches[0];
        // Once the picture is zoomed in, a finger moves over it.
        const zoomed = zoom > 1 || (window.visualViewport?.scale ?? 1) > 1.01;
        setStart(
          touches.length === 1 && !zoomed
            ? { x: touch.clientX, y: touch.clientY }
            : undefined,
        );
      },
      onTouchEnd({ changedTouches }: TouchEvent) {
        setStart(undefined);
        if (!start) return;
        const x = changedTouches[0].clientX - start.x;
        const y = changedTouches[0].clientY - start.y;
        if (Math.abs(x) > swipeFrom && Math.abs(x) > Math.abs(y))
          go(x < 0 ? 1 : -1);
      },
    },
  };
}
