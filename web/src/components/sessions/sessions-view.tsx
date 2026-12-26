import { useTranslation } from "react-i18next";
import { SessionsList } from "@/components/sessions/sessions-list";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useMachineScope } from "@/hooks/use-machines";
import { useSessions } from "@/hooks/use-sessions";
import { useSessionGroups } from "@/hooks/use-session-groups";

export function SessionsView() {
  const { t } = useTranslation();
  const sessions = useSessions();
  const scope = useMachineScope();
  const groups = useSessionGroups(sessions.data, scope.several);
  const count = sessions.data?.length;
  const empty =
    scope.machines.length === 0
      ? "noMachine"
      : scope.shown.length > 1
        ? "emptyAll"
        : "empty";

  return (
    <section aria-labelledby="sessions-title">
      <div className="flex items-baseline gap-3 pt-5">
        <h1 id="sessions-title" className="sr-only">
          {t("sessions.title")}
        </h1>
        {count !== undefined && count > 0 && (
          <p className="text-sm text-muted-foreground">
            {t("sessions.subtitle", { count })}
          </p>
        )}
      </div>

      {sessions.isPending && (
        <div role="status" aria-label={t("sessions.loading")} className="pt-6">
          <Skeleton className="h-12 w-full rounded-none" />
        </div>
      )}

      {sessions.isError && (
        <div
          role="alert"
          className="mt-6 flex flex-wrap items-center gap-4 border-y border-destructive py-4"
        >
          <p className="font-semibold text-destructive">
            {t("sessions.error")}
          </p>
          <Button
            variant="outline"
            className="h-11 px-4 text-base"
            onClick={sessions.retry}
          >
            {t("sessions.retry")}
          </Button>
        </div>
      )}

      {count === 0 && (
        <p className="border-b py-10 font-heading text-lg text-muted-foreground italic">
          {t(`sessions.${empty}`)}
        </p>
      )}

      <SessionsList groups={groups} />
    </section>
  );
}
