import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { ApiError, jobsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import { shortText } from "@/lib/short-text";
import { useNow } from "./use-now";
import { useSinceLabel } from "./use-since-label";
import { useSizeLabel } from "./use-size-label";
import { useTwoPress } from "./use-two-press";

const refreshEvery = 5_000;
const clockTick = 30_000;

const changedMeanwhile = (error: unknown) =>
  error instanceof ApiError && error.status === 404;

export function useJobs(machine: string) {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const now = useNow(clockTick);
  const sinceLabel = useSinceLabel();
  const sizeLabel = useSizeLabel();
  const queryKey = queryKeys.jobs(machine);
  const { data, isError } = useQuery({
    queryKey,
    queryFn: () => jobsApi.list(machine),
    refetchInterval: refreshEvery,
  });
  const first = useMutation({
    mutationFn: ({ id }: { id: string; order: string }) =>
      jobsApi.putFirst({ machine, id }),
    onSettled: () => queryClient.invalidateQueries({ queryKey }),
  });

  const stop = useMutation({
    mutationFn: (id: string) => jobsApi.stop({ machine, id }),
    onSettled: () => queryClient.invalidateQueries({ queryKey }),
  });
  const confirm = useTwoPress<string>();

  const jobs = isError ? [] : (data ?? []);
  const next = jobs.find((job) => !job.running);
  const order = jobs.map((job) => `${job.id} ${job.running}`).join();
  return {
    failed:
      first.isError &&
      !changedMeanwhile(first.error) &&
      first.variables.order === order,
    stopFailed:
      stop.isError &&
      !changedMeanwhile(stop.error) &&
      jobs.some((job) => job.id === stop.variables),
    disabled: first.isPending,
    stopDisabled: stop.isPending,
    jobs: jobs.map((job) => ({
      id: job.id,
      what: job.what,
      short: shortText(job.what),
      running: job.running,
      state: t(
        job.running ? "machines.jobs.running" : "machines.jobs.waiting",
        {
          since: sinceLabel(now, job.since),
        },
      ),
      asks: [
        job.memory > 0 && sizeLabel(job.memory),
        job.disk > 0 && t("machines.jobs.disk", { size: sizeLabel(job.disk) }),
        ...job.needs,
      ]
        .filter(Boolean)
        .join(" · "),
      putFirst:
        job.running || (job === next && job.first)
          ? undefined
          : () => first.mutate({ id: job.id, order }),
      stopArmed: confirm.armed === job.id,
      stopping: stop.isPending && stop.variables === job.id,
      stop:
        job.running && job.stoppable
          ? () => confirm.press(job.id, () => stop.mutate(job.id))
          : undefined,
    })),
  };
}
