import { useCallback } from "react";
import { useTranslation } from "react-i18next";

const known = {
  "input needed": "input",
  "permission prompt": "permission",
  "dialog open": "dialog",
} as const;

export function useWaitingLabel() {
  const { t } = useTranslation();
  return useCallback(
    (waitingFor: string): string =>
      Object.hasOwn(known, waitingFor)
        ? t(`sessions.waitingFor.${known[waitingFor as keyof typeof known]}`)
        : waitingFor,
    [t],
  );
}
