import { useTranslation } from "react-i18next";
import { useMachines, useRevokeMachine } from "./use-machines";
import { useNow } from "./use-now";
import { useSinceLabel } from "./use-since-label";
import { useTwoPress } from "./use-two-press";

const clockTick = 30_000;

export function useMachineRows() {
  const { t } = useTranslation();
  const machines = useMachines();
  const revoke = useRevokeMachine();
  const confirm = useTwoPress<string>();
  const now = useNow(clockTick);
  const sinceLabel = useSinceLabel();

  return {
    isPending: revoke.isPending,
    failed: revoke.isError,
    rows: (machines.data ?? []).map((machine) => ({
      id: machine.id,
      name: machine.name,
      online: machine.online,
      state: machine.online
        ? t("machines.online")
        : machine.lastSeenAt
          ? t("machines.lastSeen", {
              since: sinceLabel(now, machine.lastSeenAt),
            })
          : t("machines.never"),
      armed: confirm.armed === machine.id,
      press: () => confirm.press(machine.id, () => revoke.mutate(machine.id)),
    })),
  };
}
