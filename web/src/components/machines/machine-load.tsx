import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { useMachineLoad } from "@/hooks/use-machine-load";
import { cn } from "@/lib/utils";

export function MachineLoad({ id, name }: { id: string; name: string }) {
  const { t } = useTranslation();
  const load = useMachineLoad(id);
  if (!load) return null;

  return (
    <div className="col-span-2 col-start-2 pb-3 text-sm">
      <dl className="flex flex-wrap gap-x-6 gap-y-1">
        <div className="flex gap-x-2">
          <dt className="text-muted-foreground">{t("machines.load.memory")}</dt>
          <dd>{load.memory}</dd>
        </div>
        <div className="flex gap-x-2">
          <dt className="text-muted-foreground">{t("machines.load.disk")}</dt>
          <dd className={cn(load.diskLow && "font-semibold text-destructive")}>
            {load.disk}
          </dd>
        </div>
      </dl>
      {load.diskLow && (
        <p className="pt-1 font-semibold text-destructive">
          {t("machines.load.diskLow")}
        </p>
      )}
      {load.sessions.length > 0 && (
        <>
          <p className="pt-3 text-muted-foreground">
            {t("machines.load.sessions")}
          </p>
          <ul aria-label={t("machines.load.sessionsOf", { name })}>
            {load.sessions.map((session) => (
              <li
                key={session.id}
                className="grid grid-cols-[minmax(0,1fr)_auto] items-baseline gap-x-4"
              >
                <p className="flex min-w-0 flex-wrap items-baseline gap-x-3">
                  <Link
                    to="/machines/$machineId/sessions/$id"
                    params={session.params}
                    className="min-w-0 py-2.5 font-semibold break-words underline-offset-4 hover:underline"
                  >
                    {session.name}
                  </Link>
                  <span className="min-w-0 font-mono break-all text-muted-foreground @max-3xl/page:-mt-2 @max-3xl/page:pb-2">
                    {[session.folder, session.program]
                      .filter(Boolean)
                      .join(" · ")}
                  </span>
                </p>
                <span className="font-mono whitespace-nowrap">
                  {session.memory}
                </span>
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  );
}
