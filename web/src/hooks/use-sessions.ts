import { useMemo } from "react";
import type { Machine } from "@/lib/machine-schema";
import type { Session } from "@/lib/session-schema";
import { useChannelStore } from "@/stores/channel";
import { useMachineScope } from "./use-machines";

export type MachineSession = Session & { machine: Machine };

export function useSessions() {
  const { known, shown } = useMachineScope();
  const link = useChannelStore((state) => state.link);
  const sessions = useChannelStore((state) => state.sessions);
  const channel = useChannelStore((state) => state.channel);

  const data = useMemo((): MachineSession[] | undefined => {
    if (!known || shown.some((machine) => !sessions[machine.id]))
      return undefined;
    return shown.flatMap((machine) =>
      sessions[machine.id].map((session) => ({ ...session, machine })),
    );
  }, [known, shown, sessions]);

  return {
    data,
    isPending: data === undefined && link !== "closed",
    isError: link === "closed",
    retry: () => channel?.reconnectNow(),
  };
}
