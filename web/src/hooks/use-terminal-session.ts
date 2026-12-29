import { useChannelStore } from "@/stores/channel";

export function useTerminalSession(
  machineId: string,
  terminalId: string,
): string | undefined {
  return useChannelStore(
    (state) =>
      state.sessions[machineId]?.find(
        (session) => session.terminalId === terminalId,
      )?.id,
  );
}
