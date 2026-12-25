import {
  createColumnHelper,
  tableFeatures,
  useTable,
} from "@tanstack/react-table";
import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { folderName, thousands } from "@/lib/format";
import { waitingFirst } from "@/lib/session-order";
import type { Session } from "@/lib/session-schema";
import { useNow } from "./use-now";
import { useSinceLabel } from "./use-since-label";
import { useStatusLabel } from "./use-status-label";

const features = tableFeatures({});
const helper = createColumnHelper<typeof features, Session>();
const clockTick = 30_000;

export function useSessionsTable(sessions: Session[] | undefined) {
  const { t } = useTranslation();
  const now = useNow(clockTick);
  const sinceLabel = useSinceLabel();
  const statusLabel = useStatusLabel();

  const columns = useMemo(
    () =>
      helper.columns([
        helper.accessor("name", { header: t("sessions.columns.name") }),
        helper.accessor("profile", { header: t("sessions.columns.profile") }),
        helper.accessor("status", {
          header: t("sessions.columns.status"),
          cell: (info) => statusLabel(info.getValue()),
        }),
        helper.accessor("statusSince", {
          id: "since",
          header: t("sessions.columns.since"),
          cell: (info) => sinceLabel(now, info.getValue()),
        }),
        helper.accessor("contextTokens", {
          id: "context",
          header: t("sessions.columns.context"),
          cell: (info) => {
            const count = thousands(info.getValue());
            return count === null
              ? t("sessions.noContext")
              : t("sessions.context", { count });
          },
        }),
        helper.accessor("cwd", {
          id: "folder",
          header: t("sessions.columns.folder"),
          cell: (info) => folderName(info.getValue()),
        }),
      ]),
    [t, now, sinceLabel, statusLabel],
  );
  const data = useMemo(() => waitingFirst(sessions ?? []), [sessions]);

  return useTable({ features, columns, data });
}
