import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";

interface Drafts {
  drafts: Record<string, string>;
  write: (session: string, change: (draft: string) => string) => void;
}

// A tapped notification or a new version loads the page again: a message being written survives it.
export const useDraftStore = create<Drafts>()(
  persist(
    (set) => ({
      drafts: {},
      write: (session, change) =>
        set(({ drafts: { [session]: draft = "", ...others } }) => {
          const next = change(draft);
          return { drafts: next ? { ...others, [session]: next } : others };
        }),
    }),
    {
      name: "regie.drafts",
      storage: createJSONStorage(() => sessionStorage),
      partialize: ({ drafts }) => ({ drafts }),
    },
  ),
);
