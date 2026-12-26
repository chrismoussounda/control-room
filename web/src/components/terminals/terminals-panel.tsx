import { useTranslation } from "react-i18next";
import { TerminalLauncher } from "./terminal-launcher";
import { TerminalList } from "./terminal-list";

export function TerminalsPanel() {
  const { t } = useTranslation();

  return (
    <section className="flex flex-col gap-4">
      <h2 className="font-heading text-xl font-semibold">
        {t("terminals.title")}
      </h2>
      <TerminalLauncher />
      <TerminalList />
    </section>
  );
}
