import { useRouter } from "@tanstack/react-router";
import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

const nearBottom = 80;

const pageHeight = () => document.documentElement.scrollHeight;

export function useStickToBottom(
  first: string | undefined,
  last: unknown,
  content: unknown,
  foot: unknown,
) {
  const [atBottom, setAtBottom] = useState(true);
  const router = useRouter();
  const following = useRef(true);
  const before = useRef<{
    first?: string;
    last?: unknown;
    foot?: unknown;
    height: number;
  }>({ height: 0 });

  const barRef = useRef<HTMLDivElement>(null);
  const toBottom = useCallback(() => window.scrollTo(0, pageHeight()), []);

  const look = useCallback(() => {
    const height = pageHeight();
    before.current.height = height;
    following.current =
      window.scrollY + window.innerHeight >= height - nearBottom;
    setAtBottom(following.current);
  }, []);

  useEffect(() => {
    const onResize = () => {
      if (following.current) toBottom();
    };
    window.addEventListener("scroll", look, { passive: true });
    // Opening a tool call makes the page higher without a scroll; the event does not bubble.
    window.addEventListener("toggle", look, true);
    window.addEventListener("resize", onResize);
    // A font that arrives late wraps the lines again, without a scroll or a resize.
    document.fonts.addEventListener("loadingdone", onResize);
    return () => {
      window.removeEventListener("scroll", look);
      window.removeEventListener("toggle", look, true);
      window.removeEventListener("resize", onResize);
      document.fonts.removeEventListener("loadingdone", onResize);
    };
  }, [look, toBottom]);

  useLayoutEffect(() => {
    const height = pageHeight();
    const was = before.current;
    before.current = { first, last, foot, height };
    const older = was.first !== first;
    if (!older && was.last === last && was.foot === foot) look();
    else if (following.current) toBottom();
    else if (older) window.scrollBy(0, height - was.height);
  }, [first, last, content, foot, look, toBottom]);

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
