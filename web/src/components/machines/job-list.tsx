import { useTranslation } from "react-i18next";
import { useJobs } from "@/hooks/use-jobs";
import { cn } from "@/lib/utils";

export function JobList({ id, name }: { id: string; name: string }) {
  const { t } = useTranslation();
  const { jobs, failed, disabled } = useJobs(id);
  if (jobs.length === 0) return null;

  return (
    <div className="col-span-2 col-start-2 pb-3 text-sm">
      <p className="text-muted-foreground">{t("machines.jobs.title")}</p>
      <ul aria-label={t("machines.jobs.titleOf", { name })}>
        {jobs.map((job) => (
          <li
            key={job.id}
            className="grid min-h-11 grid-cols-[0.5rem_minmax(0,1fr)_auto] items-center gap-x-3 py-1"
          >
            <span
              aria-hidden
              className={cn(
                "size-2",
                job.running
                  ? "rounded-full bg-running"
                  : "border border-muted-foreground",
              )}
            />
            <div className="min-w-0">
              <p className="font-semibold break-words">{job.what}</p>
              <p className="flex flex-wrap gap-x-3 text-muted-foreground">
                <span>{job.state}</span>
                <span className="font-mono">{job.asks}</span>
              </p>
            </div>
            {job.putFirst && (
              <button
                type="button"
                className="min-h-11 text-muted-foreground underline underline-offset-4 hover:text-foreground"
                aria-label={t("machines.jobs.putFirstOf", { what: job.what })}
                disabled={disabled}
                onClick={job.putFirst}
              >
                {t("machines.jobs.putFirst")}
              </button>
            )}
          </li>
        ))}
      </ul>
      {failed && (
        <p role="alert" className="font-semibold text-destructive">
          {t("machines.jobs.failed")}
        </p>
      )}
    </div>
  );
}
