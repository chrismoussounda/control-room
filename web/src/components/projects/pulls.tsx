import { useTranslation } from "react-i18next";
import type { Pull } from "@/lib/project-schema";
import { cn } from "@/lib/utils";

export function Pulls({ pulls }: { pulls: Pull[] }) {
  const { t } = useTranslation();

  return (
    <ul aria-label={t("projects.pulls")}>
      {pulls.map(({ repository, number, title, url, draft, checks }) => (
        <li key={`${repository}#${number}`} className="border-b">
          <a
            href={url}
            target="_blank"
            rel="noreferrer"
            className="flex min-h-11 flex-wrap items-baseline gap-x-3 py-3 underline-offset-4 hover:underline"
          >
            <span className="font-mono text-sm">#{number}</span>
            <span className="min-w-0 flex-1 basis-48 break-words">{title}</span>
            <span
              className={cn(
                "text-sm",
                checks === "failed"
                  ? "font-semibold text-destructive"
                  : "text-muted-foreground",
              )}
            >
              {[
                draft && t("projects.draft"),
                t(`projects.checks.${checks ?? "none"}`),
              ]
                .filter(Boolean)
                .join(" · ")}
            </span>
          </a>
        </li>
      ))}
    </ul>
  );
}
