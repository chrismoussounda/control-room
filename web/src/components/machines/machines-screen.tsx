import { useTranslation } from "react-i18next";
import { PageHead } from "@/components/layout/page-head";
import { SectionHeading } from "@/components/layout/section-heading";
import { AbsenceList } from "./absence-list";
import { BusyPanel } from "./busy-panel";
import { EnrolPanel } from "./enrol-panel";
import { JournalList } from "./journal-list";
import { MachinesList } from "./machines-list";
import { NotificationsPanel } from "./notifications-panel";

export function MachinesScreen() {
  const { t } = useTranslation();

  return (
    <div className="pb-10">
      <PageHead to="/" back={t("terminals.back")}>
        {t("machines.title")}
      </PageHead>
      <section aria-labelledby="busy-title">
        <SectionHeading id="busy-title" title={t("busy.title")} />
        <BusyPanel />
        <AbsenceList />
      </section>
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
