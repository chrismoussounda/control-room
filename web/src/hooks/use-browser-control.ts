import { useQueryClient } from "@tanstack/react-query";
import {
  useMemo,
  useRef,
  useState,
  type KeyboardEvent,
  type PointerEvent,
} from "react";
import { createActionQueue } from "@/lib/action-queue";
import { ApiError, browserApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";

const dragFrom = 12;
// Used with a shared browser that does not tell the height of its page.
const dragSpeed = 2;
const keys =
  /^(Enter|Backspace|Delete|Escape|Tab|Arrow(Up|Down|Left|Right)|Home|End|PageUp|PageDown)$/;

type Failure = "control" | "action";

function spotOf(event: { clientX: number; clientY: number }, on: Element) {
  const box = on.getBoundingClientRect();
  const share = (value: number) => Math.min(1, Math.max(0, value || 0));
  return {
    x: share((event.clientX - box.x) / box.width),
    y: share((event.clientY - box.y) / box.height),
  };
}

export function useBrowserControl(
  machine: string,
  space: string,
  yours: boolean,
  {
    pageHeight,
    fingerScrolls,
  }: { pageHeight?: number; fingerScrolls: boolean },
) {
  const queryClient = useQueryClient();
  const [failure, setFailure] = useState<Failure>();
  // Kept here, and not in the field, which goes away when control ends.
  const [draft, setDraft] = useState("");
  const finger = useRef<{
    clientX: number;
    clientY: number;
    lastY: number;
    drags: boolean;
  }>(undefined);
  const act = useMemo(
    () =>
      createActionQueue(
        (action) => browserApi.act(machine, space, action),
        (error, undone = []) => {
          const refused = error instanceof ApiError && error.status === 409;
          setFailure(error ? (refused ? "control" : "action") : undefined);
          if (refused) {
            const lost = undone.map((action) =>
              action.do === "text" ? action.value : "",
            );
            setDraft((written) => lost.join("") + written);
          }
          void queryClient.invalidateQueries({
            queryKey: queryKeys.browser(machine),
          });
        },
      ),
    [machine, space, queryClient],
  );

  const handlers = {
    onPointerDown(event: PointerEvent) {
      const { clientX, clientY } = event;
      finger.current =
        event.button === 0 && event.isPrimary
          ? { clientX, clientY, lastY: clientY, drags: false }
          : undefined;
    },
    onPointerMove(event: PointerEvent) {
      const from = finger.current;
      if (!from || event.pointerType !== "touch" || !event.isPrimary) return;
      from.drags ||= Math.abs(from.clientY - event.clientY) > dragFrom;
      if (!from.drags || !fingerScrolls) return;
      const moved = from.lastY - event.clientY;
      if (moved === 0) return;
      from.lastY = event.clientY;
      const { height } = event.currentTarget.getBoundingClientRect();
      const speed = pageHeight && height ? pageHeight / height : dragSpeed;
      act({
        do: "wheel",
        ...spotOf(from, event.currentTarget),
        value: moved * speed,
      });
    },
    // The browser has taken the finger to move the picture.
    onPointerCancel() {
      finger.current = undefined;
    },
    onPointerUp(event: PointerEvent) {
      const from = finger.current;
      finger.current = undefined;
      if (!from || from.drags) return;
      act({ do: "click", ...spotOf(from, event.currentTarget) });
    },
    onKeyDown(event: KeyboardEvent<HTMLElement>) {
      const shortcut = event.ctrlKey || event.metaKey || event.altKey;
      // Windows tells AltGr, which types @ or #, as Ctrl and Alt together.
      if (shortcut && !event.getModifierState("AltGraph")) return;
      if (event.key === "Escape" && event.shiftKey) event.currentTarget.blur();
      else if (event.key.length === 1) act({ do: "text", value: event.key });
      else if (keys.test(event.key))
        act({
          do: "key",
          value: event.shiftKey ? `Shift+${event.key}` : event.key,
        });
      else return;
      event.preventDefault();
    },
  };

  return {
    act,
    failure,
    draft,
    setDraft,
    write() {
      if (draft) act({ do: "text", value: draft });
      setDraft("");
    },
    handlers: yours ? handlers : {},
    toggle: () => act({ do: yours ? "give" : "take" }),
    // Added by hand: React listens to the wheel passively, and the page would scroll as well.
    wheel(element: HTMLElement | null) {
      if (!element || !yours) return;
      const turned = (event: WheelEvent) => {
        event.preventDefault();
        act({ do: "wheel", ...spotOf(event, element), value: event.deltaY });
      };
      element.addEventListener("wheel", turned, { passive: false });
      return () => element.removeEventListener("wheel", turned);
    },
    open(address: string) {
      const typed = address.trim();
      if (!typed) return;
      const scheme = /^https?:\/\//i.test(typed)
        ? ""
        : /^(localhost|127\.)/i.test(typed)
          ? "http://"
          : "https://";
      act({ do: "open", value: scheme + typed });
    },
  };
}
