import { useQueries } from "@tanstack/react-query";
import { approvalsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import { useMachineScope } from "./use-machines";
import { useNow } from "./use-now";
import { useSinceLabel } from "./use-since-label";

const refreshEvery = 5_000;
const clockTick = 30_000;

export function useApprovals() {
  const { shown, several } = useMachineScope();
  const now = useNow(clockTick);
  const sinceLabel = useSinceLabel();
  const machines = shown.filter((machine) => machine.online);
  const lists = useQueries({
    queries: machines.map((machine) => ({
      queryKey: queryKeys.approvals(machine.id),
      queryFn: () => approvalsApi.list(machine.id),
      refetchInterval: refreshEvery,
    })),
  });

  return machines.flatMap((machine, index) => {
    const { data, isError } = lists[index];
    if (!data || isError) return [];
    return data.map((approval) => ({
      id: approval.id,
      params: { machineId: machine.id, id: approval.id },
      action: approval.action,
      title: approval.title,
      place: [several && machine.name, approval.project, approval.branch]
        .filter(Boolean)
        .join(" · "),
      since: sinceLabel(now, approval.askedAt),
    }));
  });
}
