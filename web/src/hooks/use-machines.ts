import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { machinesApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import { useMachineStore } from "@/stores/machine";

export function useMachines() {
  return useQuery({ queryKey: queryKeys.machines, queryFn: machinesApi.list });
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
