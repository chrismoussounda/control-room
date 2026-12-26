import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { folderName, thousands } from "@/lib/format";
import { groupSessions } from "@/lib/session-order";
import type { Session } from "@/lib/session-schema";
import { useNow } from "./use-now";
import { useSinceLabel } from "./use-since-label";
import { useStatusLabel } from "./use-status-label";

const clockTick = 30_000;

export function useSessionGroups(sessions: Session[] | undefined) {
  const { t } = useTranslation();
  const now = useNow(clockTick);
  const sinceLabel = useSinceLabel();
  const statusLabel = useStatusLabel();

  return useMemo(
    () =>
      groupSessions(sessions ?? []).map(({ group, sessions }) => ({
        group,
        title: t(`sessions.groups.${group}`),
        rows: sessions.map((session) => {
          const count = thousands(session.contextTokens);
          const folder = folderName(session.cwd);
          return {
            key: `${session.profile}/${session.id}/${session.pid}`,
            name: session.name,
            detail:
              (group === "waiting" && session.waitingFor) ||
              statusLabel(session.status),
            folder: folder === session.name ? undefined : folder,
            profile: session.profile,
            since: sinceLabel(now, session.statusSince),
            context:
              count === null
                ? t("sessions.noContext")
                : t("sessions.context", { count }),
          };
        }),
      })),
    [sessions, t, now, sinceLabel, statusLabel],
  );
}
