import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { ApiError, approvalsApi } from "@/lib/api";
import { checkRows } from "@/lib/check-rows";
import { queryKeys } from "@/lib/query-keys";
import { useDurationLabel } from "./use-duration-label";

const refreshEvery = 5_000;

export function useApprovalChecks(machine: string, id: string) {
  const { t } = useTranslation();
  const durationLabel = useDurationLabel();
  const { data, error } = useQuery({
    queryKey: queryKeys.approvalChecks(machine, id),
    queryFn: () => approvalsApi.checks(machine, id),
    refetchInterval: ({ state }) =>
      state.data?.every((check) => check.state === "passed")
        ? false
        : refreshEvery,
    retry: false,
  });

  const rows = checkRows(data ?? []).map((row) => {
    if (row.kind === "all")
      return {
        key: row.name,
        name: row.name,
        detail: t("approvals.verified.everyCommit", { count: row.commits }),
        state: "passed" as const,
      };
    const { check, at } = row;
    const ended = check.state === "passed" || check.state === "failed";
    return {
      key: `${check.name} ${check.commit} ${check.light}`,
      name: check.name,
      detail: [
        check.light && check.commit.slice(0, 7),
        ended && durationLabel(check.tookMs),
      ]
        .filter(Boolean)
        .join(" · "),
      state: check.state || ("missing" as const),
      logAt: check.state === "failed" ? at : undefined,
    };
  });
  // An agent too old to run checks does not know the route.
  const unknown = error instanceof ApiError && error.status === 404;
  return { rows, failed: !data && error !== null && !unknown };
}

export function useCheckLog(machine: string, id: string, at: number) {
  const { data, isError } = useQuery({
    queryKey: queryKeys.checkLog(machine, id, at),
    queryFn: () => approvalsApi.checkLog(machine, id, at),
    retry: false,
  });
  return { log: data, failed: isError };
}
