import { useQueries, useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { browserApi } from "@/lib/api";
import type { BrowserSpace } from "@/lib/browser-schema";
import { hostOf } from "@/lib/format";
import { queryKeys } from "@/lib/query-keys";
import { useMachineScope } from "./use-machines";

const refreshEvery = 5_000;
const refreshWatchedEvery = 2_000;

export function useSpaceLabel() {
  const { t } = useTranslation();
  return (space: BrowserSpace) => ({
    title: space.kept
      ? `${space.project} · ${space.name}`
      : t("browser.throwaway", { project: space.project }),
    site: hostOf(space.url) || t("browser.blank"),
  });
}

export function useBrowserSpaces() {
  const { shown } = useMachineScope();
  const online = shown.filter((machine) => machine.online);
  return useQueries({
    queries: online.map((machine) => ({
      queryKey: queryKeys.browser(machine.id),
      queryFn: () => browserApi.spaces(machine.id),
      refetchInterval: refreshEvery,
    })),
    combine: (results) =>
      results.flatMap((result, index) =>
        (result.data ?? []).map((space) => ({
          ...space,
          machine: online[index],
        })),
      ),
  });
}

export function useBrowserSpace(
  machine: string,
  id: string,
  { watched = true } = {},
) {
  const { data } = useQuery({
    queryKey: queryKeys.browser(machine),
    queryFn: () => browserApi.spaces(machine),
    refetchInterval: watched ? refreshWatchedEvery : refreshEvery,
  });
  return data?.find((space) => space.id === id);
}
