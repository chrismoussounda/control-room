import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { ApiError, projectsApi } from "@/lib/api";
import { resumeProfile } from "@/lib/resume-profile";
import { queryKeys } from "@/lib/query-keys";
import type { PastConversation } from "@/lib/project-schema";
import { useResumedStore } from "@/stores/resumed";
import { useProfiles } from "./use-terminals";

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
  const profiles = useProfiles([{ id: machine, online: true }])[machine];
  const past = useQuery({
    queryKey: queryKeys.conversations(machine, project),
    queryFn: () => projectsApi.conversations(machine, project),
    refetchInterval: refreshEvery,
  });
  const resume = useMutation({
    mutationFn: (input: { session: string; profile: string }) =>
      projectsApi.resume({ machine, project, ...input }),
    onSuccess: (terminal, { session }) => {
      start(`${machine}/${session}`, terminal.id);
      void navigate({
        to: "/machines/$machineId/sessions/$id",
        params: { machineId: machine, id: session },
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
    profileFor: (one: PastConversation) => resumeProfile(one, profiles),
    resume: (one: PastConversation) => {
      const profile = resumeProfile(one, profiles);
      if (profile) resume.mutate({ session: one.id, profile });
    },
    resuming: resume.isPending ? resume.variables.session : undefined,
    failure: failureOf(resume.error),
    failedOn: resume.isError ? resume.variables.session : undefined,
  };
}
