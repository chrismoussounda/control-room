import { useLocation } from "@tanstack/react-router";
import { findSession } from "@/lib/session-order";
import { useChannelStore } from "@/stores/channel";
import { useMachines } from "./use-machines";
import { usePane } from "./use-pane";

declare module "@tanstack/react-router" {
  interface HistoryState {
    title?: string;
  }
}

// A closed session is no longer in the list of its machine: its title comes with the link.
export function usePastTitle() {
  const pane = usePane();
  const title = useLocation({ select: ({ state }) => state.title });
  return pane ? pane.title : title;
}

export function useSession(machineId: string, id: string) {
  const session = useChannelStore((state) =>
    findSession(state.sessions[machineId], id),
  );
  const machines = useMachines();
  const missing = useChannelStore(
    (state) => state.sessions[machineId] !== undefined && !session,
  );
  // The hub also empties the list of a machine that it lost: its sessions may still be open.
  const offline =
    !session &&
    machines.data?.find(({ id }) => id === machineId)?.online === false;
  return { session, offline, ended: missing && !offline };
}
