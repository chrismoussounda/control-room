import { useRouter } from "@tanstack/react-router";
import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { elementArea, windowArea } from "@/lib/scroll-area";
import { usePane } from "./use-pane";

const nearBottom = 80;

export function useStickToBottom(
  first: string | undefined,
  last: unknown,
  content: unknown,
  foot: unknown,
) {
  const [atBottom, setAtBottom] = useState(true);
  const router = useRouter();
  const scroller = usePane()?.scroller;
  const area = useMemo(
    () => (scroller ? elementArea(scroller) : windowArea),
    [scroller],
  );
  const following = useRef(true);
  const before = useRef<{
    first?: string;
    last?: unknown;
    foot?: unknown;
    height: number;
  }>({ height: 0 });

  const barRef = useRef<HTMLDivElement>(null);
  const toBottom = useCallback(() => area.scrollTo(area.height()), [area]);

  const look = useCallback(() => {
    const height = area.height();
    before.current.height = height;
    following.current = area.end() >= height - nearBottom;
    setAtBottom(following.current);
  }, [area]);

  useEffect(
    () =>
      area.watch({
        scroll: look,
        resize: () => {
          if (following.current) toBottom();
        },
      }),
    [area, look, toBottom],
  );

  useLayoutEffect(() => {
    const height = area.height();
    const was = before.current;
    before.current = { first, last, foot, height };
    const older = was.first !== first;
    if (!older && was.last === last && was.foot === foot) look();
    else if (following.current) toBottom();
    else if (older) area.scrollBy(height - was.height);
  }, [first, last, content, foot, area, look, toBottom]);

  // The router puts each page it opens at its top, after a conversation read before went to its end.
  useEffect(
    () =>
      router.subscribe("onRendered", () => {
        if (following.current) toBottom();
      }),
    [router, toBottom],
  );

  // The bar at the foot grows with what is typed in it, over the end of the page.
  useEffect(() => {
    const observer = new ResizeObserver(() => {
      if (following.current) toBottom();
    });
    observer.observe(barRef.current!);
    return () => observer.disconnect();
  }, [toBottom]);

  return { atBottom, toBottom, barRef };
}
