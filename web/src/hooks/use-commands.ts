import { useQuery } from "@tanstack/react-query";
import { sessionsApi } from "@/lib/api";
import { commandTyped, matchingCommands } from "@/lib/command-search";
import { queryKeys } from "@/lib/query-keys";

const keptFor = 10 * 60_000;

export function useCommands(machine: string, session: string, draft: string) {
  const typed = commandTyped(draft);
  const { data, isPending, isError } = useQuery({
    queryKey: queryKeys.commands(machine, session),
    queryFn: () => sessionsApi.commands({ machine, session }),
    enabled: typed !== undefined,
    staleTime: keptFor,
    retry: false,
  });
  if (typed === undefined) return undefined;
  return { isPending, isError, found: matchingCommands(data ?? [], typed) };
}
