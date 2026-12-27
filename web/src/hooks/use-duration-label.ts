import { useCallback } from "react";
import { useTranslation } from "react-i18next";
import { duration } from "@/lib/format";

export function useDurationLabel() {
  const { t } = useTranslation();
  return useCallback(
    (ms: number): string => {
      const { unit, ...parts } = duration(ms);
      return t(`duration.${unit}`, parts);
    },
    [t],
  );
}
