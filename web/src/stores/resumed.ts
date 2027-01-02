import { create } from "zustand";
import { findSession } from "@/lib/session-order";
import { useChannelStore } from "./channel";

interface Resumed {
  terminals: Partial<Record<string, string>>;
  start: (machine: string, session: string, terminal: string) => void;
}

const keyOf = (machine: string, session: string) => `${machine}/${session}`;

export const useResumedStore = create<Resumed>()((set) => ({
  terminals: {},
  start: (machine, session, terminal) => {
    if (findSession(useChannelStore.getState().sessions[machine], session))
      return;
    set(({ terminals }) => ({
      terminals: { ...terminals, [keyOf(machine, session)]: terminal },
    }));
  },
}));

export const useResumedIn = (machine: string, session: string) =>
  useResumedStore((state) => state.terminals[keyOf(machine, session)]);

// Whatever page is shown: a session that came and went must not look like one that never came.
useChannelStore.subscribe(({ sessions }) => {
  const { terminals } = useResumedStore.getState();
  const waiting = Object.entries(terminals).filter(([key]) => {
    const [machine, session] = key.split("/");
    return !findSession(sessions[machine], session);
  });
  if (waiting.length < Object.keys(terminals).length)
    useResumedStore.setState({ terminals: Object.fromEntries(waiting) });
});
