import { useQuery } from "@tanstack/react-query";
import { useEffect, useMemo } from "react";
import { sessionsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import type { Session } from "@/lib/session-schema";
import { withRunning } from "@/lib/subagents";

const refreshEvery = 5_000;

export function useSubagents(
  machine: string,
  id: string,
  session: Session | undefined,
) {
  const all = useQuery({
    queryKey: queryKeys.subagents(machine, id),
    queryFn: () => sessionsApi.subagents({ machine, session: id }),
    refetchInterval: session ? refreshEvery : false,
  });
  const running = session?.subagents;
  const isOpen = session !== undefined;
  const { refetch } = all;
  useEffect(() => {
    if (!isOpen) void refetch();
  }, [isOpen, refetch]);
  const subagents = useMemo(
    () =>
      isOpen ? withRunning(all.data ?? [], running ?? []) : (all.data ?? []),
    [all.data, running, isOpen],
  );
  return { subagents };
}
