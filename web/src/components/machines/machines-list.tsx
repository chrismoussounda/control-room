import { useTranslation } from "react-i18next";
import { useMachineRows } from "@/hooks/use-machine-rows";
import { cn } from "@/lib/utils";
import { JobList } from "./job-list";
import { MachineLoad } from "./machine-load";

export function MachinesList() {
  const { t } = useTranslation();
  const { rows, isPending, failed } = useMachineRows();

  if (rows.length === 0)
    return (
      <p className="border-b py-10 font-heading text-lg text-muted-foreground italic">
        {t("sessions.noMachine")}
      </p>
    );

  return (
    <>
      <ul aria-label={t("machines.title")}>
        {rows.map((row) => (
          <li
            key={row.id}
            className="grid grid-cols-[0.5rem_minmax(0,1fr)_auto] items-baseline gap-x-3 border-b"
          >
            <span
              aria-hidden
              className={cn(
                "mt-5 size-2 self-start",
                row.online
                  ? "rounded-full bg-running"
                  : "border border-muted-foreground",
              )}
            />
            <p className="flex min-w-0 flex-wrap items-baseline gap-x-3 py-3 break-words">
              <span className="min-w-0 font-semibold">{row.name}</span>
              <span className="text-sm text-muted-foreground">{row.state}</span>
            </p>
            <button
              type="button"
              className={cn(
                "min-h-11 text-sm underline underline-offset-4",
                row.armed
                  ? "font-semibold text-destructive"
                  : "text-muted-foreground hover:text-foreground",
              )}
              disabled={isPending}
              onClick={row.press}
            >
              {row.armed ? t("machines.confirmRevoke") : t("machines.revoke")}
            </button>
            {row.online && <MachineLoad id={row.id} name={row.name} />}
            {row.online && <JobList id={row.id} name={row.name} />}
          </li>
        ))}
      </ul>
      {failed && (
        <p role="alert" className="py-3 font-semibold text-destructive">
          {t("machines.revokeFailed")}
        </p>
      )}
    </>
  );
}
