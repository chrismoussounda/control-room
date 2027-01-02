import { useMemo } from "react";
import { useTranslation } from "react-i18next";
import { folderName, thousands } from "@/lib/format";
import { groupSessions } from "@/lib/session-order";
import { subagentAddress } from "@/lib/subagent-place";
import { useNow } from "./use-now";
import type { MachineSession } from "./use-sessions";
import { useSharedWork } from "./use-shared-work";
import { useSinceLabel } from "./use-since-label";
import { useStatusLabel } from "./use-status-label";
import { useWaitingLabel } from "./use-waiting-label";

const clockTick = 30_000;

export function useSessionGroups(
  sessions: MachineSession[] | undefined,
  showMachine: boolean,
) {
  const { t } = useTranslation();
  const now = useNow(clockTick);
  const sinceLabel = useSinceLabel();
  const statusLabel = useStatusLabel();
  const waitingLabel = useWaitingLabel();
  const sharedWork = useSharedWork();

  return useMemo(
    () =>
      groupSessions(sessions ?? []).map(({ group, sessions }) => ({
        group,
        title: t(`sessions.groups.${group}`),
        rows: sessions.map((session) => {
          const count = thousands(session.contextTokens);
          const folder = folderName(session.cwd);
          return {
            key: `${session.machine.id}/${session.profile}/${session.id}/${session.pid}`,
            machine: showMachine ? session.machine.name : undefined,
            name: session.name || folder,
            conversation: { machineId: session.machine.id, id: session.id },
            terminal: session.terminalId && {
              machineId: session.machine.id,
              id: session.terminalId,
            },
            detail:
              group === "waiting" && session.waitingFor
                ? waitingLabel(session.waitingFor)
                : statusLabel(session.status),
            folder: folder === session.name ? undefined : folder,
            subagents: (session.subagents ?? []).map((subagent) => ({
              id: subagent.id,
              name: subagent.description || t("subagents.one"),
              conversation: {
                machineId: session.machine.id,
                id: subagentAddress({
                  session: session.id,
                  subagent: subagent.id,
                }),
              },
            })),
            shared: sharedWork(session.machine.id, session),
            profile: session.profile,
            since: sinceLabel(now, session.statusSince),
            context:
              count === null
                ? t("sessions.noContext")
                : t("sessions.context", { count }),
          };
        }),
      })),
    [
      sessions,
      showMachine,
      t,
      now,
      sinceLabel,
      statusLabel,
      waitingLabel,
      sharedWork,
    ],
  );
}
