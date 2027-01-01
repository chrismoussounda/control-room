import { useQueries } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { busyApi } from "@/lib/api";
import { dateTime, folderName } from "@/lib/format";
import { queryKeys } from "@/lib/query-keys";
import { useMachines } from "./use-machines";

const refreshEvery = 30_000;
const known = [
  "question",
  "held",
  "relaunch",
  "outcome",
  "asked_again",
] as const;
type Known = (typeof known)[number];

export function useAbsence() {
  const { t, i18n } = useTranslation();
  const online = (useMachines().data ?? []).filter((machine) => machine.online);
  const journals = useQueries({
    queries: online.map((machine) => ({
      queryKey: queryKeys.absence(machine.id),
      queryFn: () => busyApi.absence(machine.id),
      refetchInterval: refreshEvery,
    })),
  });

  const entries = online
    .flatMap((machine, index) =>
      (journals[index].data ?? []).map((entry) => ({
        ...entry,
        // Never the position: each new entry would shift it and close the one being read.
        key: [
          machine.id,
          entry.at.getTime(),
          entry.session,
          entry.kind,
          entry.detail,
        ].join("/"),
        machine,
      })),
    )
    .sort((a, b) => b.at.getTime() - a.at.getTime())
    .map(({ key, at, kind, session, cwd, detail, machine }) => {
      const [firstLine, ...rest] = detail.trim().split("\n");
      return {
        key,
        at: dateTime(at, i18n.language),
        kind: known.includes(kind as Known)
          ? t(`absence.kinds.${kind as Known}`)
          : kind,
        params: { machineId: machine.id, id: session },
        folder: folderName(cwd),
        firstLine,
        rest: rest.join("\n").trim(),
      };
    });

  return { entries, failed: journals.some(({ isError }) => isError) };
}
