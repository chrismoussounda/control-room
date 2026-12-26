import { useChannelStore } from "@/stores/channel";

export function useSession(machineId: string, id: string) {
  const session = useChannelStore((state) =>
    state.sessions[machineId]?.find((candidate) => candidate.id === id),
  );
  const ended = useChannelStore(
    (state) => state.sessions[machineId] !== undefined && !session,
  );
  return { session, ended };
}
