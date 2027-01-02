import {
  type QueryClient,
  useMutation,
  useQueries,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { terminalsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import type { Profiles, Terminal } from "@/lib/terminal-schema";
import { useChannelStore } from "@/stores/channel";
import { useMachineScope } from "./use-machines";

const refreshEvery = 5_000;
const profilesRefreshEvery = 30_000;

export function useTerminals() {
  const { shown } = useMachineScope();
  const online = shown.filter((machine) => machine.online);
  return useQueries({
    queries: online.map((machine) => ({
      queryKey: queryKeys.terminals(machine.id),
      queryFn: () => terminalsApi.list(machine.id),
      refetchInterval: refreshEvery,
    })),
    combine: (results) =>
      results.flatMap((result, index) =>
        (result.data ?? []).map((terminal) => ({
          ...terminal,
          machine: online[index],
        })),
      ),
  });
}

// The terminal of a listed session is reached from that session.
export function useLooseTerminals() {
  const terminals = useTerminals();
  const sessions = useChannelStore((state) => state.sessions);
  return terminals.filter(
    ({ id, machine }) =>
      !sessions[machine.id]?.some(({ terminalId }) => terminalId === id),
  );
}

export function useTerminal(machine: string, id: string | undefined) {
  const { machines } = useMachineScope();
  const online = machines.some(
    (candidate) => candidate.id === machine && candidate.online,
  );
  const terminals = useQuery({
    queryKey: queryKeys.terminals(machine),
    queryFn: () => terminalsApi.list(machine),
    enabled: online && id !== undefined,
    refetchInterval: refreshEvery,
  });
  const terminal = terminals.data?.find((candidate) => candidate.id === id);
  return {
    terminal,
    missing: id !== undefined && terminals.isSuccess && !terminal,
  };
}

async function keepTerminal(
  queryClient: QueryClient,
  machine: string,
  terminal: Terminal,
) {
  const queryKey = queryKeys.terminals(machine);
  // An answer already on its way does not hold this terminal yet.
  await queryClient.cancelQueries({ queryKey });
  queryClient.setQueryData<Terminal[]>(
    queryKey,
    (known) =>
      known && [...known.filter(({ id }) => id !== terminal.id), terminal],
  );
  void queryClient.invalidateQueries({ queryKey });
}

export function useKeepTerminal(machine: string) {
  const queryClient = useQueryClient();
  return (terminal: Terminal) => keepTerminal(queryClient, machine, terminal);
}

export function useProfiles(
  machines: { id: string; online: boolean }[],
): Partial<Record<string, Profiles>> {
  return useQueries({
    queries: machines.map(({ id, online }) => ({
      queryKey: queryKeys.profiles(id),
      queryFn: () => terminalsApi.profiles(id),
      enabled: online,
      refetchInterval: profilesRefreshEvery,
    })),
    combine: (results) =>
      Object.fromEntries(
        results.map((result, index) => [machines[index].id, result.data]),
      ),
  });
}

// What is given here runs even when the screen was hidden before the answer, unlike a callback of mutate().
export function useCreateTerminal(
  onCreated?: (machine: string, terminal: Terminal) => void,
) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: terminalsApi.create,
    onSuccess: async (terminal, { machine }) => {
      await keepTerminal(queryClient, machine, terminal);
      onCreated?.(machine, terminal);
    },
  });
}

export function useCloseTerminal(onClosed?: () => void) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: terminalsApi.close,
    onSuccess: (_answer, { machine }) => {
      onClosed?.();
      return queryClient.invalidateQueries({
        queryKey: queryKeys.terminals(machine),
      });
    },
  });
}
