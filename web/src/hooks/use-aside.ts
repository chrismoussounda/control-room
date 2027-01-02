import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { ApiError, sessionsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";

const lookEvery = 1_000;

export function useAside(machine: string, session: string) {
  const client = useQueryClient();
  const queryKey = queryKeys.asides(machine, session);
  const [open, setOpen] = useState(false);
  const { data: exchanges = [] } = useQuery({
    queryKey,
    queryFn: () => sessionsApi.asides({ machine, session }),
    enabled: ({ state }) => open || state.data?.at(-1)?.state === "answering",
    refetchInterval: ({ state }) =>
      state.data?.at(-1)?.state === "answering" ? lookEvery : false,
  });
  const ask = useMutation({
    mutationFn: (question: string) =>
      sessionsApi.ask({ machine, session, question }),
    onSettled: () => client.invalidateQueries({ queryKey }),
  });
  const isAnswering = ask.isPending || exchanges.at(-1)?.state === "answering";

  return {
    exchanges,
    open,
    isAnswering,
    asking: ask.isPending ? ask.variables : undefined,
    failure: ask.isError
      ? {
          question: ask.variables,
          why:
            ask.error instanceof ApiError && ask.error.status === 409
              ? ("held" as const)
              : ("failed" as const),
        }
      : undefined,
    show: () => setOpen(true),
    hide: () => setOpen(false),
    ask(question: string) {
      setOpen(true);
      if (isAnswering) return false;
      if (question) ask.mutate(question);
      return true;
    },
  };
}
