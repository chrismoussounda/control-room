import { useCallback } from "react";
import { useTranslation } from "react-i18next";

const known = ["idle", "busy", "shell", "waiting"] as const;
type Known = (typeof known)[number];

export function useStatusLabel() {
  const { t } = useTranslation();
  return useCallback(
    (status: string): string =>
      known.includes(status as Known)
        ? t(`sessions.status.${status as Known}`)
        : status,
    [t],
  );
}
