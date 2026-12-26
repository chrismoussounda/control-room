import { useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { channelApi } from "@/lib/api";
import { createChannel } from "@/lib/channel";
import { queryKeys } from "@/lib/query-keys";
import { resetChannelStore, useChannelStore } from "@/stores/channel";

export function useChannel() {
  const queryClient = useQueryClient();

  useEffect(() => {
    const channel = createChannel({
      connect: channelApi.open,
      onState: (link) => useChannelStore.setState({ link }),
      onMachines: (machines) => {
        // An answer still on its way was asked before this push and would put an older list back.
        void queryClient.cancelQueries({ queryKey: queryKeys.machines });
        queryClient.setQueryData(queryKeys.machines, machines);
        useChannelStore.setState(({ sessions }) => ({
          sessions: Object.fromEntries(
            machines
              .filter((machine) => sessions[machine.id])
              .map((machine) => [machine.id, sessions[machine.id]]),
          ),
        }));
      },
      onSessions: (machine, list) =>
        useChannelStore.setState(({ sessions }) => ({
          sessions: { ...sessions, [machine]: list },
        })),
    });
    useChannelStore.setState({ channel });
    channel.start();

    return () => {
      channel.stop();
      resetChannelStore();
    };
  }, [queryClient]);
}
