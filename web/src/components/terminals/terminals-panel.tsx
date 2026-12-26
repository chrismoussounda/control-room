import { useTranslation } from "react-i18next";
import { SectionHeading } from "@/components/layout/section-heading";
import { TerminalLauncher } from "./terminal-launcher";
import { TerminalList } from "./terminal-list";

export function TerminalsPanel() {
  const { t } = useTranslation();

  return (
    <section aria-labelledby="terminals-title">
      <SectionHeading id="terminals-title" title={t("terminals.title")} />
      <TerminalLauncher />
      <TerminalList />
    </section>
  );
}
