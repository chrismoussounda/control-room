import { type ReactNode, useCallback, useMemo, useState } from "react";
import { type Pane, PaneProvider } from "@/hooks/use-pane";

export function PaneFrame({
  title,
  active,
  isActive,
  close,
  openTerminal,
  children,
}: Omit<Pane, "scroller"> & { children: ReactNode }) {
  const [scroller, setScroller] = useState<HTMLElement | null>(null);
  // A hidden tab lets go of its elements, and takes the same ones back.
  const keep = useCallback((element: HTMLElement | null) => {
    if (element) setScroller(element);
  }, []);
  const pane = useMemo(
    () =>
      scroller && { scroller, title, active, isActive, close, openTerminal },
    [scroller, title, active, isActive, close, openTerminal],
  );

  return (
    <div ref={keep} className="@container/page h-full overflow-y-auto">
      <div className="flex min-h-full flex-col px-4 @3xl/page:px-7">
        {pane && <PaneProvider value={pane}>{children}</PaneProvider>}
      </div>
    </div>
  );
}
