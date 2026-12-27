import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

const nearBottom = 80;

const pageHeight = () => document.documentElement.scrollHeight;

// Follows a page that grows downwards while the reader is at its end, and keeps the reader's place
// when it grows upwards.
export function useStickToBottom(
  first: string | undefined,
  last: unknown,
  foot: unknown,
) {
  const [atBottom, setAtBottom] = useState(true);
  const following = useRef(true);
  const before = useRef({ first, height: 0 });

  const toBottom = useCallback(() => window.scrollTo(0, pageHeight()), []);

  useEffect(() => {
    const look = () => {
      const height = pageHeight();
      before.current.height = height;
      following.current =
        window.scrollY + window.innerHeight >= height - nearBottom;
      setAtBottom(following.current);
    };
    const onResize = () => {
      if (following.current) toBottom();
    };
    window.addEventListener("scroll", look, { passive: true });
    // Opening a tool call makes the page higher without a scroll; the event does not bubble.
    window.addEventListener("toggle", look, true);
    window.addEventListener("resize", onResize);
    return () => {
      window.removeEventListener("scroll", look);
      window.removeEventListener("toggle", look, true);
      window.removeEventListener("resize", onResize);
    };
  }, [toBottom]);

  useLayoutEffect(() => {
    const height = pageHeight();
    if (following.current) toBottom();
    else if (before.current.first !== first)
      window.scrollBy(0, height - before.current.height);
    before.current = { first, height };
  }, [first, last, foot, toBottom]);

  return { atBottom, toBottom };
}
