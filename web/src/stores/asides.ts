import { create } from "zustand";
import type { AsideExchange } from "@/lib/aside-schema";

interface Asides {
  exchanges: Record<string, AsideExchange[]>;
  add: (session: string, exchange: AsideExchange) => void;
  settle: (session: string, id: number, change: Partial<AsideExchange>) => void;
}

export const useAsideStore = create<Asides>()((set) => ({
  exchanges: {},
  add: (session, exchange) =>
    set(({ exchanges }) => ({
      exchanges: {
        ...exchanges,
        [session]: [...(exchanges[session] ?? []), exchange],
      },
    })),
  settle: (session, id, change) =>
    set(({ exchanges }) => ({
      exchanges: {
        ...exchanges,
        [session]: (exchanges[session] ?? []).map((one) =>
          one.id === id ? { ...one, ...change } : one,
        ),
      },
    })),
}));
