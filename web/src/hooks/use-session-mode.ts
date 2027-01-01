import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { sessionsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";

const refreshEvery = 5_000;

export function useSessionMode(machine: string, session: string) {
  const queryClient = useQueryClient();
  const queryKey = queryKeys.mode(machine, session);
  const { data: mode } = useQuery({
    queryKey,
    queryFn: () => sessionsApi.mode({ machine, session }),
    refetchInterval: refreshEvery,
    retry: false,
  });
  const next = useMutation({
    mutationFn: async () => {
      // A reading that is under way would bring the old mode back.
      await queryClient.cancelQueries({ queryKey });
      return sessionsApi.nextMode({ machine, session });
    },
    onSuccess: (moved) => queryClient.setQueryData(queryKey, moved),
  });

  return {
    mode: mode || undefined,
    next: () => next.mutate(),
    isMoving: next.isPending,
    failed: next.isError,
  };
}
