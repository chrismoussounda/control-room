import { Columns2 } from "lucide-react";
import { useTranslation } from "react-i18next";
import { useSideBySide } from "@/hooks/use-desk";

export function SideBySide() {
  const { t } = useTranslation();
  const { count, show } = useSideBySide();
  if (count < 2) return null;

  return (
    <button
      type="button"
      title={t("desk.sideBySideHint")}
      className="flex min-h-9 shrink-0 items-center gap-1.5 border px-2 text-sm hover:bg-muted"
      onClick={show}
    >
      <Columns2 aria-hidden className="size-4" />
      {t("desk.sideBySide")}
      <span className="font-mono text-xs text-muted-foreground">{count}</span>
    </button>
  );
}
