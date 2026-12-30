import { useCallback, useMemo } from "react";
import { useTranslation } from "react-i18next";
import { folderName } from "@/lib/format";
import type { Session } from "@/lib/session-schema";
import { sharedWork } from "@/lib/shared-work";
import { useChannelStore } from "@/stores/channel";
import { useMachines } from "./use-machines";

export interface SharedWorkNote {
  kind: string;
  text: string;
  clash: boolean;
}

export function useSharedWork() {
  const { t } = useTranslation();
  const { data: machines } = useMachines();
  const sessions = useChannelStore((state) => state.sessions);
  const all = useMemo(
    () =>
      Object.entries(sessions).flatMap(([machine, open]) =>
        open.map((session) => ({ machine, session })),
      ),
    [sessions],
  );

  return useCallback(
    (machine: string, session: Session): SharedWorkNote[] =>
      sharedWork({ machine, session }, all).map(({ kind, others, clash }) => {
        const names = others.map((other) => {
          const name = other.session.name || folderName(other.session.cwd);
          if (other.machine === machine) return name;
          return t("sessions.shared.elsewhere", {
            name,
            machine: machines?.find(({ id }) => id === other.machine)?.name,
          });
        });
        return {
          kind,
          text: t(`sessions.shared.${kind}`, { names: names.join(", ") }),
          clash,
        };
      }),
    [all, machines, t],
  );
}
