import { useQuery } from "@tanstack/react-query";
import { sessionsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";

const refreshEvery = 5_000;

export function useSessions() {
  return useQuery({
    queryKey: queryKeys.sessions,
    queryFn: sessionsApi.list,
    refetchInterval: refreshEvery,
  });
}
