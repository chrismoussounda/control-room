import { useTranslation } from "react-i18next";
import { useJournal } from "@/hooks/use-journal";

export function JournalList() {
  const { t } = useTranslation();
  const entries = useJournal();

  if (entries.length === 0)
    return (
      <p className="border-b py-6 text-muted-foreground">
        {t("journal.empty")}
      </p>
    );

  return (
    <ul aria-label={t("journal.title")}>
      {entries.map((entry) => (
        <li
          key={entry.id}
          className="grid grid-cols-1 gap-x-4 border-b py-2 text-sm @3xl/page:grid-cols-[9rem_12rem_minmax(0,1fr)]"
        >
          <span className="font-mono text-muted-foreground">{entry.at}</span>
          <span className="font-semibold">{entry.kind}</span>
          <span className="min-w-0 break-words">
            {entry.machine && <span className="mr-3">{entry.machine}</span>}
            <span className="font-mono text-muted-foreground">
              {entry.detail}
            </span>
          </span>
        </li>
      ))}
    </ul>
  );
}
