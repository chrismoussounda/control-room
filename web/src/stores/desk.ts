import { normalizeWorkspaceModel } from "react-resizable-panels";
import { create } from "zustand";
import { persist } from "zustand/middleware";
import { afterChange, type Desk, emptyDesk } from "@/lib/desk-model";
import { placeOf } from "@/lib/desk-tabs";

interface DeskState extends Desk {
  // Set while the workspace is on screen: it then holds the layout, and is told of a change.
  show: ((desk: Desk) => void) | null;
}

export function readDesk(stored: unknown): Desk {
  const { model, active } = (stored ?? {}) as {
    model?: unknown;
    active?: unknown;
  };
  const known = normalizeWorkspaceModel<null>(model, {
    mapTab: (tab) => (placeOf(tab.id) ? tab : null),
  });
  if (!known) return emptyDesk;
  return afterChange({ model: known, active: String(active) }, known);
}

export const useDeskStore = create<DeskState>()(
  persist((): DeskState => ({ ...emptyDesk, show: null }), {
    name: "regie.desk",
    version: 1,
    partialize: ({ model, active }) => ({ model, active }),
    merge: (stored, state) => ({ ...state, ...readDesk(stored) }),
  }),
);

export function changeDesk(change: (desk: Desk) => Desk) {
  const { model, active, show } = useDeskStore.getState();
  const next = change({ model, active });
  useDeskStore.setState(next);
  if (next.model !== model) show?.(next);
}
