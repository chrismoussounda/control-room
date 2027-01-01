import { useChannelStore } from "@/stores/channel";

export function useWaitingTerminal(
  machineId: string,
  id: string,
): number | undefined {
  return useChannelStore((state) =>
    state.sessions[machineId]
      ?.find(
        (session) => session.terminalId === id && session.status === "waiting",
      )
      ?.statusSince.getTime(),
  );
}
