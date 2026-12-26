import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { terminalsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";

const refreshEvery = 5_000;
const profilesRefreshEvery = 30_000;

export function useTerminals() {
  return useQuery({
    queryKey: queryKeys.terminals,
    queryFn: terminalsApi.list,
    refetchInterval: refreshEvery,
  });
}

export function useProfiles() {
  return useQuery({
    queryKey: queryKeys.profiles,
    queryFn: terminalsApi.profiles,
    refetchInterval: profilesRefreshEvery,
  });
}

export function useCreateTerminal() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: terminalsApi.create,
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.terminals }),
  });
}

export function useCloseTerminal() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: terminalsApi.close,
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.terminals }),
  });
}
