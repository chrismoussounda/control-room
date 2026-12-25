import { useTranslation } from "react-i18next";
import { SessionsCards } from "@/components/sessions/sessions-cards";
import { SessionsTable } from "@/components/sessions/sessions-table";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useSessions } from "@/hooks/use-sessions";
import { useSessionsTable } from "@/hooks/use-sessions-table";

export function SessionsView() {
  const { t } = useTranslation();
  const sessions = useSessions();
  const table = useSessionsTable(sessions.data);
  const count = sessions.data?.length;

  return (
    <section className="flex flex-col gap-6">
      <div>
        <h1 className="font-heading text-2xl font-semibold">
          {t("sessions.title")}
        </h1>
        {count !== undefined && (
          <p className="text-base text-muted-foreground">
            {t("sessions.subtitle", { count })}
          </p>
        )}
      </div>

      {sessions.isPending && (
        <div role="status" aria-label={t("sessions.loading")}>
          <Skeleton className="h-14 w-full" />
        </div>
      )}

      {sessions.isError && (
        <div
          role="alert"
          className="flex flex-wrap items-center gap-4 rounded-lg border border-destructive/40 p-4 text-base"
        >
          <p className="text-destructive">{t("sessions.error")}</p>
          <Button
            variant="outline"
            className="h-11 px-4 text-base"
            onClick={() => void sessions.refetch()}
          >
            {t("sessions.retry")}
          </Button>
        </div>
      )}

      {count === 0 && (
        <p className="rounded-lg border p-8 text-center text-base text-muted-foreground">
          {t("sessions.empty")}
        </p>
      )}

      {count !== undefined && count > 0 && (
        <>
          <div className="hidden rounded-lg border md:block">
            <SessionsTable table={table} />
          </div>
          <div className="md:hidden">
            <SessionsCards table={table} />
          </div>
        </>
      )}
    </section>
  );
}
