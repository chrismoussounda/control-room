import { useLocation } from "@tanstack/react-router";
import { findSession } from "@/lib/session-order";
import { useChannelStore } from "@/stores/channel";
import { useMachines } from "./use-machines";

declare module "@tanstack/react-router" {
  interface HistoryState {
    title?: string;
  }
}

// A closed session is no longer in the list of its machine: its title comes with the link.
export const usePastTitle = () =>
  useLocation({ select: ({ state }) => state.title });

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
