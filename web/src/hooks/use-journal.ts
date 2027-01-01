import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { journalApi } from "@/lib/api";
import { dateTime } from "@/lib/format";
import { queryKeys } from "@/lib/query-keys";

const refreshEvery = 30_000;
const known = [
  "login",
  "passkey_added",
  "machine_enrolled",
  "machine_revoked",
  "terminal_opened",
  "terminal_closed",
  "session_taken",
  "approval_yes",
  "message_sent",
  "file_sent",
  "approval_no",
] as const;
type Known = (typeof known)[number];

export function useJournal() {
  const { t, i18n } = useTranslation();
  const journal = useQuery({
    queryKey: queryKeys.journal,
    queryFn: journalApi.list,
    refetchInterval: refreshEvery,
  });

  return useMemo(
    () =>
      (journal.data ?? []).map((entry) => ({
        id: entry.id,
        at: dateTime(entry.at, i18n.language),
        kind: known.includes(entry.kind as Known)
          ? t(`journal.kinds.${entry.kind as Known}`)
          : entry.kind,
        machine: entry.machine,
        detail: entry.detail,
      })),
    [journal.data, t, i18n.language],
  );
}
