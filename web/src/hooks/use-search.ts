import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { filesApi } from "@/lib/api";
import { byFile } from "@/lib/file-view";
import { queryKeys } from "@/lib/query-keys";

export function useSearch(machine: string, project: string, text: string) {
  const { data, isPending, isError } = useQuery({
    queryKey: queryKeys.search(machine, project, text),
    queryFn: () => filesApi.search(machine, project, text),
    // Going back from a file must not search the whole project again.
    staleTime: 60_000,
    refetchOnWindowFocus: false,
    retry: false,
  });
  const files = useMemo(() => data && byFile(data.matches), [data]);

  return { files, cut: data?.cut ?? false, isPending, isError };
}
