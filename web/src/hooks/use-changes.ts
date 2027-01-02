import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo } from "react";
import { changesApi, type FilePlace } from "@/lib/api";
import { diffFiles } from "@/lib/git-diff";
import { queryKeys } from "@/lib/query-keys";

export function useChanges(machine: string, project: string) {
  const client = useQueryClient();
  const queryKey = queryKeys.changes(machine, project);
  const { data, isPending, isError, isFetching } = useQuery({
    queryKey,
    queryFn: () => changesApi.list(machine, project),
    // Git reads every checkout of the project: too much to do again at each return to the page.
    refetchOnWindowFocus: false,
    retry: false,
  });

  return {
    places: data?.places,
    noRepository: data?.checkouts === 0,
    isPending,
    isError,
    isReading: isFetching,
    readAgain: () => client.invalidateQueries({ queryKey }),
  };
}

export function useChangesDiff(place: FilePlace, enabled: boolean) {
  const { data, isPending, isError } = useQuery({
    queryKey: queryKeys.changesDiff(place),
    queryFn: () => changesApi.diff(place),
    refetchOnWindowFocus: false,
    retry: false,
    enabled,
  });
  const files = useMemo(() => diffFiles(data?.text ?? ""), [data]);

  return {
    files,
    hidden: data?.hidden ?? 0,
    cut: data?.cut ?? false,
    isPending,
    isError,
  };
}
