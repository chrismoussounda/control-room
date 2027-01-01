import { useQueries, useQuery } from "@tanstack/react-query";
import { projectsApi } from "@/lib/api";
import { pullsOf, sessionsOf } from "@/lib/project-links";
import { queryKeys } from "@/lib/query-keys";
import { useChannelStore } from "@/stores/channel";
import { useMachineScope } from "./use-machines";

const refreshEvery = 60_000;
// The agent keeps what GitHub said for as long.
const pullsEvery = 120_000;

const listOf = (machine: string) => ({
  queryKey: queryKeys.projects(machine),
  queryFn: () => projectsApi.list(machine),
  refetchInterval: refreshEvery,
});

const pullsFrom = (machine: string, enabled: boolean) => ({
  queryKey: queryKeys.pulls(machine),
  queryFn: () => projectsApi.pulls(machine),
  refetchInterval: pullsEvery,
  retry: false,
  enabled,
});

export function useProjects() {
  const { known, shown, several } = useMachineScope();
  const online = shown.filter((machine) => machine.online);
  const sessions = useChannelStore((state) => state.sessions);
  const lists = useQueries({
    queries: online.map((machine) => listOf(machine.id)),
  });
  const pulls = useQueries({
    queries: online.map((machine, index) =>
      pullsFrom(machine.id, (lists[index]?.data?.length ?? 0) > 0),
    ),
  });

  return {
    several,
    isPending: !known || lists.some((list) => list.isPending),
    unread: online.filter((_, index) => lists[index]?.isError),
    pullsFailed: pulls.some((answer) => answer.isError),
    projects: online
      .flatMap((machine, index) =>
        (lists[index]?.data ?? []).map((project) => ({
          ...project,
          machine,
          pulls: pullsOf(project, pulls[index]?.data ?? []),
          open: sessionsOf(project, sessions[machine.id] ?? []).length,
        })),
      )
      .sort((a, b) => b.handoffAt.getTime() - a.handoffAt.getTime()),
  };
}

export function useProject(machine: string, name: string) {
  const list = useQuery(listOf(machine));
  const project = list.data?.find((project) => project.name === name);
  const pulls = useQuery(pullsFrom(machine, project !== undefined));
  const handoff = useQuery({
    queryKey: queryKeys.handoff(machine, name),
    queryFn: () => projectsApi.handoff(machine, name),
    refetchInterval: refreshEvery,
  });
  const sessions = useChannelStore((state) => state.sessions[machine]);

  return {
    project,
    pulls: project ? pullsOf(project, pulls.data ?? []) : [],
    pullsFailed: pulls.isError,
    sessions: project ? sessionsOf(project, sessions ?? []) : [],
    handoff: handoff.data,
    isPending: handoff.isPending,
    isError: handoff.isError && !handoff.data,
  };
}
