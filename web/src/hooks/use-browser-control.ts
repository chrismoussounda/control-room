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
) {
  const queryClient = useQueryClient();
  const [failure, setFailure] = useState<Failure>();
  // Kept here, and not in the field, which goes away when control ends.
  const [draft, setDraft] = useState("");
  const start = useRef<{ clientX: number; clientY: number }>(undefined);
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
      start.current =
        event.button === 0 && event.isPrimary
          ? { clientX: event.clientX, clientY: event.clientY }
          : undefined;
    },
    // The browser has taken the finger to move the picture.
    onPointerCancel() {
      start.current = undefined;
    },
    onPointerUp(event: PointerEvent) {
      const from = start.current;
      start.current = undefined;
      if (!from) return;
      const spot = spotOf(from, event.currentTarget);
      const moved = from.clientY - event.clientY;
      if (event.pointerType === "touch" && Math.abs(moved) > dragFrom)
        act({ do: "wheel", ...spot, value: moved * dragSpeed });
      else act({ do: "click", ...spot });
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
