import { useCallback } from "react";
import { useTranslation } from "react-i18next";
import { since } from "@/lib/format";

export function useSinceLabel() {
  const { t } = useTranslation();
  return useCallback(
    (now: Date, from: Date): string => {
      const elapsed = since(now, from);
      switch (elapsed.unit) {
        case "unknown":
          return t("since.unknown");
        case "now":
          return t("since.now");
        case "minutes":
          return t("since.minutes", { minutes: elapsed.minutes });
        case "hours":
          return t("since.hours", {
            hours: elapsed.hours,
            minutes: String(elapsed.minutes).padStart(2, "0"),
          });
        case "days":
          return t("since.days", { count: elapsed.days });
      }
    },
    [t],
  );
}
