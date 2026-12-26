import { useTranslation } from "react-i18next";
import { SectionHeading } from "@/components/layout/section-heading";
import { useMachineScope } from "@/hooks/use-machines";
import { TerminalLauncher } from "./terminal-launcher";
import { TerminalList } from "./terminal-list";

export function TerminalsPanel() {
  const { t } = useTranslation();
  const { machines } = useMachineScope();

  if (machines.length === 0) return null;

  return (
    <section aria-labelledby="terminals-title">
      <SectionHeading id="terminals-title" title={t("terminals.title")} />
      <TerminalLauncher />
      <TerminalList />
    </section>
  );
}
