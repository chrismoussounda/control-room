import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { useNotifications } from "@/hooks/use-notifications";

export function NotificationsPanel() {
  const { t } = useTranslation();
  const { supported, on, unchecked, toggle, disabled, failure } =
    useNotifications();

  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b py-4">
      <Button
        variant="outline"
        className="h-11 px-4 text-base"
        disabled={!supported || disabled}
        onClick={toggle}
      >
        {t(
          unchecked
            ? "notifications.retry"
            : on
              ? "notifications.stop"
              : "notifications.start",
        )}
      </Button>
      <p className="text-sm text-muted-foreground">
        {t(
          supported
            ? on
              ? "notifications.on"
              : "notifications.hint"
            : "notifications.unsupported",
        )}
      </p>
      {failure && (
        <p role="alert" className="basis-full font-semibold text-destructive">
          {t(`notifications.${failure}`)}
        </p>
      )}
    </div>
  );
}
