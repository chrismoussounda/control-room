import { create } from "zustand";
import type { SentMessage } from "@/lib/sent-messages";

interface SentMessages {
  sent: Record<string, SentMessage[]>;
  change: (
    session: string,
    change: (sent: SentMessage[]) => SentMessage[],
  ) => void;
}

export const useSentStore = create<SentMessages>()((set) => ({
  sent: {},
  change: (session, change) =>
    set(({ sent: { [session]: held = [], ...others } }) => {
      const next = change(held);
      return { sent: next.length ? { ...others, [session]: next } : others };
    }),
}));
