import { useTranslation } from "react-i18next";
import { TerminalLauncher } from "@/components/terminals/terminal-launcher";
import { useMachineScope } from "@/hooks/use-machines";

export function StartPane() {
  const { t } = useTranslation();
  const { machines } = useMachineScope();

  return (
    <section className="w-full max-w-5xl py-8">
      <h1 className="font-heading text-xl font-semibold">{t("desk.start")}</h1>
      <p className="pt-1 pb-4 text-sm text-muted-foreground">
        {t("desk.startHint")}
      </p>
      {machines.length > 0 && <TerminalLauncher />}
    </section>
  );
}
