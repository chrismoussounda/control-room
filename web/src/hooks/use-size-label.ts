import { useCallback } from "react";
import { useTranslation } from "react-i18next";
import { size } from "@/lib/format";

export function useSizeLabel() {
  const { t, i18n } = useTranslation();
  return useCallback(
    (bytes: number): string => {
      const { value, unit } = size(bytes, i18n.language);
      return t(`machines.load.size.${unit}`, { value });
    },
    [t, i18n.language],
  );
}
