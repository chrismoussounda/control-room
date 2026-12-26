import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { sessionsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import { reconnectDelay } from "@/lib/terminal-stream";

const refreshEvery = 30_000;

export function useSessions() {
  return useQuery({
    queryKey: queryKeys.sessions,
    queryFn: sessionsApi.list,
    refetchInterval: refreshEvery,
  });
}

export function useSessionsStream() {
  const queryClient = useQueryClient();

  useEffect(() => {
    let socket: WebSocket | undefined;
    let retry: ReturnType<typeof setTimeout> | undefined;
    let attempt = 0;
    let stopped = false;

    const connect = () => {
      socket = sessionsApi.openStream();
      socket.onopen = () => {
        attempt = 0;
      };
      socket.onmessage = (event: MessageEvent<unknown>) => {
        if (typeof event.data !== "string") return;
        const sessions = sessionsApi.readFrame(event.data);
        if (!sessions) return;
        // An answer still on its way was asked before this push and would put an older list back.
        void queryClient.cancelQueries({ queryKey: queryKeys.sessions });
        queryClient.setQueryData(queryKeys.sessions, sessions);
      };
      socket.onclose = () => {
        if (stopped) return;
        // Asking the agent at once shows that it is gone without waiting for the next poll.
        void queryClient.invalidateQueries({ queryKey: queryKeys.sessions });
        retry = setTimeout(connect, reconnectDelay(attempt));
        attempt += 1;
      };
    };
    connect();

    return () => {
      stopped = true;
      clearTimeout(retry);
      socket?.close();
    };
  }, [queryClient]);
}
