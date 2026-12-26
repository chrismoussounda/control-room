import { useChannelStore } from "@/stores/channel";

// Names the question the terminal's session waits on: another question has another name.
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
