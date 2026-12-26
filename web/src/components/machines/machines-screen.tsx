import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { SectionHeading } from "@/components/layout/section-heading";
import { EnrolPanel } from "./enrol-panel";
import { JournalList } from "./journal-list";
import { MachinesList } from "./machines-list";
import { NotificationsPanel } from "./notifications-panel";

export function MachinesScreen() {
  const { t } = useTranslation();

  return (
    <div className="pb-10">
      <Link
        to="/"
        className="inline-block min-h-11 pt-3 text-sm text-muted-foreground underline underline-offset-4"
      >
        {t("terminals.back")}
      </Link>
      <section aria-labelledby="machines-title">
        <SectionHeading id="machines-title" title={t("machines.title")} />
        <MachinesList />
        <EnrolPanel />
      </section>
      <section aria-labelledby="device-title">
        <SectionHeading id="device-title" title={t("notifications.title")} />
        <NotificationsPanel />
      </section>
      <section aria-labelledby="journal-title">
        <SectionHeading id="journal-title" title={t("journal.title")} />
        <JournalList />
      </section>
    </div>
  );
}
