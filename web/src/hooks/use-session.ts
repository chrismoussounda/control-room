import { findSession } from "@/lib/session-order";
import { useChannelStore } from "@/stores/channel";

export function useSession(machineId: string, id: string) {
  const session = useChannelStore((state) =>
    findSession(state.sessions[machineId], id),
  );
  const ended = useChannelStore(
    (state) => state.sessions[machineId] !== undefined && !session,
  );
  return { session, ended };
}
