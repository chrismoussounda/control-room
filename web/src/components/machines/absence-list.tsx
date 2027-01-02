import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { useAbsence } from "@/hooks/use-absence";

export function AbsenceList() {
  const { t } = useTranslation();
  const { entries, failed } = useAbsence();
  if (entries.length === 0 && !failed) return null;

  return (
    <>
      <h3 className="pt-4 pb-1 font-semibold">{t("absence.title")}</h3>
      {failed && (
        <p role="alert" className="py-2 font-semibold text-destructive">
          {t("absence.failed")}
        </p>
      )}
      <ul
        aria-label={t("absence.title")}
        className="max-h-96 overflow-y-auto border-b"
      >
        {entries.map((entry) => (
          <li
            key={entry.key}
            className="grid grid-cols-1 gap-x-4 border-t py-2 text-sm @3xl/page:grid-cols-[9rem_14rem_minmax(0,1fr)]"
          >
            <span className="font-mono text-muted-foreground">{entry.at}</span>
            <span>
              <span className="font-semibold">{entry.kind}</span>{" "}
              <Link
                to="/machines/$machineId/sessions/$id"
                params={entry.params}
                className="text-muted-foreground underline underline-offset-4"
              >
                {entry.folder}
              </Link>
            </span>
            {entry.rest ? (
              <details className="min-w-0 break-words">
                <summary className="cursor-pointer">{entry.firstLine}</summary>
                <p className="whitespace-pre-wrap text-muted-foreground">
                  {entry.rest}
                </p>
              </details>
            ) : (
              <span className="min-w-0 break-words">{entry.firstLine}</span>
            )}
          </li>
        ))}
      </ul>
    </>
  );
}
