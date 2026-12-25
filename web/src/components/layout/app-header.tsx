import { useTranslation } from "react-i18next";
import { useAgentStatus } from "@/hooks/use-agent-status";
import { cn } from "@/lib/utils";

export function AppHeader() {
  const { t } = useTranslation();
  const status = useAgentStatus();

  return (
    <header className="flex h-14 items-center gap-3 border-b bg-card px-4 md:px-6">
      <span className="font-heading text-lg font-semibold">
        {t("app.name")}
      </span>
      {status !== "unknown" && (
        <span className="ml-auto flex items-center gap-2 text-sm">
          <span
            aria-hidden
            className={cn(
              "size-2.5 rounded-full",
              status === "connected" ? "bg-emerald-500" : "bg-destructive",
            )}
          />
          {t(`app.${status}`)}
        </span>
      )}
    </header>
  );
}
