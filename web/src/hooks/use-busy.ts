import { useMutation, useQueries, useQueryClient } from "@tanstack/react-query";
import { busyApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import { useMachines } from "./use-machines";
import { useNow } from "./use-now";
import { useSinceLabel } from "./use-since-label";

const refreshEvery = 10_000;
const clockTick = 30_000;

export function useBusy() {
  const queryClient = useQueryClient();
  const machines = useMachines().data ?? [];
  const online = machines.filter((machine) => machine.online);
  const now = useNow(clockTick);
  const sinceLabel = useSinceLabel();
  const states = useQueries({
    queries: online.map((machine) => ({
      queryKey: queryKeys.busy(machine.id),
      queryFn: () => busyApi.get(machine.id),
      refetchInterval: refreshEvery,
    })),
  });
  const away = online.flatMap((machine, index) => {
    const state = states[index].data;
    return state?.busy ? [{ name: machine.name, since: state.since }] : [];
  });
  const busy = away.length > 0;
  const everywhere = online.length > 0 && away.length === online.length;
  const first = away
    .flatMap(({ since }) => since ?? [])
    .sort((a, b) => a.getTime() - b.getTime())[0];

  const change = useMutation({
    mutationFn: async (next: boolean) => {
      const answers = await Promise.allSettled(
        online.map(async ({ id }) => {
          const queryKey = queryKeys.busy(id);
          const state = await busyApi.set(id, next);
          // An answer asked for before the change would bring the old state back.
          await queryClient.cancelQueries({ queryKey });
          queryClient.setQueryData(queryKey, state);
        }),
      );
      if (answers.some(({ status }) => status === "rejected"))
        throw new Error("a machine did not take the change");
    },
  });

  return {
    offline: online.length === 0,
    unreached: machines
      .filter((machine) => !machine.online)
      .map(({ name }) => name),
    busy,
    everywhere,
    // Named only when the machines differ: one of them may have been out of reach at the last change.
    partly: everywhere ? [] : away.map(({ name }) => name),
    since: first && sinceLabel(now, first),
    disabled:
      online.length === 0 ||
      change.isPending ||
      states.some(({ isPending }) => isPending),
    failure: change.isError
      ? ("failed" as const)
      : states.some(({ isError }) => isError)
        ? ("unchecked" as const)
        : undefined,
    // One machine that never takes the change must not keep the others busy.
    toggle: () => change.mutate(!busy),
  };
}
