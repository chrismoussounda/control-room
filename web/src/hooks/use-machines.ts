import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo } from "react";
import { machinesApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import { useMachineStore } from "@/stores/machine";
import { useSignedIn } from "./use-auth";

export function useMachines() {
  const signedIn = useSignedIn();
  return useQuery({
    queryKey: queryKeys.machines,
    queryFn: machinesApi.list,
    enabled: signedIn,
  });
}

export function useMachineScope() {
  const { data } = useMachines();
  const stored = useMachineStore((state) => state.selected);
  const select = useMachineStore((state) => state.select);

  return useMemo(() => {
    const machines = data ?? [];
    const selected = machines.find((machine) => machine.id === stored);
    return {
      known: data !== undefined,
      machines,
      selected,
      shown: selected ? [selected] : machines,
      several: machines.length > 1,
      select,
    };
  }, [data, stored, select]);
}

export function useRevokeMachine() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: machinesApi.revoke,
    onSuccess: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: queryKeys.machines }),
        queryClient.invalidateQueries({ queryKey: queryKeys.journal }),
      ]),
  });
}
