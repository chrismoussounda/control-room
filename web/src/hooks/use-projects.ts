import { useQueries, useQuery } from "@tanstack/react-query";
import { projectsApi } from "@/lib/api";
import { groupProjects } from "@/lib/project-groups";
import { pullsOf, sessionsOf } from "@/lib/project-links";
import type { Machine } from "@/lib/machine-schema";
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

function useProjectPlaces(machines: Machine[]) {
  const online = machines.filter((machine) => machine.online);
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
    isPending: lists.some((list) => list.isPending),
    unread: online.filter((_, index) => lists[index]?.isError),
    pullsFailed: online.filter((_, index) => pulls[index]?.isError),
    groups: groupProjects(
      online.flatMap((machine, index) =>
        (lists[index]?.data ?? []).map((project) => ({
          ...project,
          machine,
          pulls: pullsOf(project, pulls[index]?.data ?? []),
          open: sessionsOf(project, sessions[machine.id] ?? []).length,
        })),
      ),
    ),
  };
}

export function useProjects() {
  const { known, shown, several } = useMachineScope();
  const { groups, isPending, unread, pullsFailed } = useProjectPlaces(shown);
  return {
    unread,
    pullsFailed: pullsFailed.length > 0,
    projects: groups,
    several,
    isPending: !known || isPending,
  };
}

export function useProject(machine: string, name: string) {
  const { machines } = useMachineScope();
  const { groups, pullsFailed } = useProjectPlaces(machines);
  const group = groups.find(({ places }) =>
    places.some((place) => place.name === name && place.machine.id === machine),
  );
  const places = group?.places ?? [];
  const handoff = useQuery({
    queryKey: queryKeys.handoff(machine, name),
    queryFn: () => projectsApi.handoff(machine, name),
    refetchInterval: refreshEvery,
  });
  const sessions = useChannelStore((state) => state.sessions);

  return {
    places,
    place: places.find((place) => place.machine.id === machine),
    pulls: group?.pulls ?? [],
    pullsFailed: pullsFailed.some(({ id }) =>
      places.some((place) => place.machine.id === id),
    ),
    sessions: places.flatMap((place) =>
      sessionsOf(place, sessions[place.machine.id] ?? []).map((session) => ({
        session,
        machine: place.machine,
      })),
    ),
    handoff: handoff.data,
    isPending: handoff.isPending,
    isError: handoff.isError && !handoff.data,
  };
}
