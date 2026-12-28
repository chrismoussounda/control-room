import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { useBusy } from "@/hooks/use-busy";

export function BusyPanel() {
  const { t } = useTranslation();
  const {
    offline,
    unreached,
    busy,
    everywhere,
    partly,
    since,
    disabled,
    failure,
    toggle,
  } = useBusy();

  return (
    <div className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b py-4">
      <Button
        variant={busy ? "default" : "outline"}
        className="h-11 px-4 text-base"
        disabled={disabled}
        onClick={toggle}
      >
        {t(busy ? "busy.stop" : "busy.start")}
      </Button>
      <p className="text-sm text-muted-foreground">
        {offline
          ? t("busy.offline")
          : everywhere
            ? t("busy.on", { since })
            : partly.length > 0
              ? t("busy.partly", { machines: partly.join(", ") })
              : t("busy.hint")}
      </p>
      {!offline && unreached.length > 0 && (
        <p className="basis-full text-sm text-muted-foreground">
          {t("busy.unreached", { machines: unreached.join(", ") })}
        </p>
      )}
      {failure && (
        <p role="alert" className="basis-full font-semibold text-destructive">
          {t(`busy.${failure}`)}
        </p>
      )}
    </div>
  );
}
