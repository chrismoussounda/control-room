import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { HubUnreachable } from "@/components/layout/hub-unreachable";
import { SessionsList } from "@/components/sessions/sessions-list";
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

      {sessions.isError && <HubUnreachable retry={sessions.retry} />}

      {count === 0 && (
        <p className="border-b py-10 font-heading text-lg text-muted-foreground italic">
          {t(`sessions.${empty}`)}
          {empty === "noMachine" && (
            <Link
              to="/machines"
              className="mt-2 flex min-h-11 w-fit items-center font-sans text-base text-foreground not-italic underline underline-offset-4"
            >
              {t("machines.enrol")}
            </Link>
          )}
        </p>
      )}

      <SessionsList groups={groups} />
    </section>
  );
}
