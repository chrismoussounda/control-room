import { create } from "zustand";

interface Resumed {
  terminals: Partial<Record<string, string>>;
  start: (session: string, terminal: string) => void;
  forget: (session: string) => void;
}

export const useResumedStore = create<Resumed>()((set) => ({
  terminals: {},
  start: (session, terminal) =>
    set(({ terminals }) => ({
      terminals: { ...terminals, [session]: terminal },
    })),
  forget: (session) =>
    set(({ terminals }) => ({
      terminals: { ...terminals, [session]: undefined },
    })),
}));
