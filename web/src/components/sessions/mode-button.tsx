import { useTranslation } from "react-i18next";
import { useSessionMode } from "@/hooks/use-session-mode";

export function ModeButton({
  machineId,
  sessionId,
}: {
  machineId: string;
  sessionId: string;
}) {
  const { t } = useTranslation();
  const { mode, next, isMoving, failed } = useSessionMode(machineId, sessionId);
  if (!mode) return null;

  return (
    <div className="flex items-center gap-3 text-sm text-muted-foreground">
      <button
        type="button"
        className="min-h-11 underline underline-offset-4 disabled:opacity-50"
        title={t("conversation.mode.next")}
        disabled={isMoving}
        onClick={next}
      >
        {t("conversation.mode.title")} {t(`conversation.mode.${mode}`)}
      </button>
      {failed && (
        <p role="alert" className="text-destructive">
          {t("conversation.mode.failed")}
        </p>
      )}
    </div>
  );
}
