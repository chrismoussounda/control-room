import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { ApiError, projectsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import type { PastConversation } from "@/lib/project-schema";
import { useResumedStore } from "@/stores/resumed";
import { useKeepTerminal } from "./use-terminals";

const refreshEvery = 60_000;

type Failure = "open" | "gone" | "offline" | "agent";

function failureOf(error: Error | null): Failure | undefined {
  if (!error) return undefined;
  const status = error instanceof ApiError ? error.status : undefined;
  if (status === 409) return "open";
  if (status === 404) return "gone";
  return status === 503 ? "offline" : "agent";
}

export function useConversations(machine: string, project: string) {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const start = useResumedStore((state) => state.start);
  const keepTerminal = useKeepTerminal(machine);
  const past = useQuery({
    queryKey: queryKeys.conversations(machine, project),
    queryFn: () => projectsApi.conversations(machine, project),
    refetchInterval: refreshEvery,
  });
  const resume = useMutation({
    mutationFn: (input: {
      session: string;
      title: string;
      profile: string;
      handOver: boolean;
    }) => projectsApi.resume({ machine, project, ...input }),
    onSuccess: async (terminal, { session, title }) => {
      await keepTerminal(terminal);
      start(machine, session, terminal.id);
      void navigate({
        to: "/machines/$machineId/sessions/$id",
        params: { machineId: machine, id: session },
        state: { title },
      });
    },
    onSettled: () =>
      queryClient.invalidateQueries({
        queryKey: queryKeys.conversations(machine, project),
      }),
  });

  return {
    conversations: past.data ?? [],
    failed: past.isError && !past.data,
    resume: ({ id, title, advice }: PastConversation, handOver: boolean) => {
      if (advice.profile)
        resume.mutate({
          session: id,
          title,
          profile: advice.profile,
          handOver,
        });
    },
    resuming: resume.isPending ? resume.variables.session : undefined,
    failure: failureOf(resume.error),
    failedOn: resume.isError ? resume.variables.session : undefined,
  };
}
