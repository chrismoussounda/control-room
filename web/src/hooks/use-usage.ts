import { useQuery } from "@tanstack/react-query";
import { sessionsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import { mostPressing, sharesOf } from "@/lib/usage";

const refreshEvery = 15_000;

export function useUsage(machine: string, session: string) {
  const { data } = useQuery({
    queryKey: queryKeys.usage(machine, session),
    queryFn: () => sessionsApi.usage({ machine, session }),
    refetchInterval: refreshEvery,
    retry: false,
  });
  if (!data) return undefined;
  const shares = sharesOf(data);
  const most = mostPressing(shares);
  return most && { ...data, shares, most };
}
