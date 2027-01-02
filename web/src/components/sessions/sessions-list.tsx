import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { SectionHeading } from "@/components/layout/section-heading";
import type { useSessionGroups } from "@/hooks/use-session-groups";
import { cn } from "@/lib/utils";
import { RunningSubagents } from "./running-subagents";
import { SessionMark } from "./session-mark";
import { SharedWork } from "./shared-work";

export function SessionsList({
  groups,
}: {
  groups: ReturnType<typeof useSessionGroups>;
}) {
  const { t } = useTranslation();

  return groups.map(({ group, title, rows }) => {
    const waiting = group === "waiting";
    return (
      <section key={group} aria-labelledby={`sessions-${group}`}>
        <SectionHeading
          id={`sessions-${group}`}
          title={title}
          count={rows.length}
          accent={waiting}
        />
        <ul>
          {rows.map((row) => (
            <li
              key={row.key}
              className="grid grid-cols-[0.5rem_minmax(0,1fr)_auto] items-baseline gap-x-3 gap-y-1 border-b py-3 @3xl/page:grid-cols-[0.5rem_minmax(0,1fr)_11rem_4rem_6rem]"
            >
              <SessionMark
                group={group}
                className="mt-2 self-start @3xl/page:mt-0 @3xl/page:self-center"
              />
              <div className="contents @3xl/page:block @3xl/page:min-w-0 @3xl/page:break-words">
                <Link
                  to="/machines/$machineId/sessions/$id"
                  params={row.conversation}
                  className={cn(
                    "-my-2.5 min-w-0 py-2.5 font-semibold break-words underline-offset-4 hover:underline",
                    waiting && "font-heading text-lg",
                  )}
                >
                  {row.name}
                </Link>
                <span className="col-span-2 col-start-2 row-start-2 flex min-w-0 flex-wrap gap-x-3 text-sm text-muted-foreground @3xl/page:contents">
                  <span
                    className={cn(
                      "@3xl/page:ml-3 @3xl/page:text-base",
                      waiting
                        ? "text-foreground"
                        : "@3xl/page:text-muted-foreground",
                    )}
                  >
                    {row.detail}
                  </span>
                  {row.terminal && (
                    <Link
                      to="/machines/$machineId/terminals/$id"
                      params={row.terminal}
                      aria-label={t(
                        waiting ? "sessions.answerTo" : "sessions.openOf",
                        { name: row.name },
                      )}
                      className="-my-3 inline-flex min-h-11 items-center px-1 font-semibold text-foreground underline underline-offset-4 @3xl/page:ml-3"
                    >
                      {t(waiting ? "sessions.answer" : "sessions.open")}
                    </Link>
                  )}
                  {row.machine && (
                    <span className="@3xl/page:ml-3 @3xl/page:text-sm @3xl/page:text-muted-foreground">
                      <span className="sr-only">
                        {t("sessions.fields.machine")}{" "}
                      </span>
                      {row.machine}
                    </span>
                  )}
                  {row.folder && (
                    <span className="font-mono @3xl/page:ml-3 @3xl/page:text-sm @3xl/page:text-muted-foreground">
                      {row.folder}
                    </span>
                  )}
                </span>
              </div>
              <p className="col-span-2 col-start-2 row-start-3 flex flex-wrap gap-x-4 text-xs text-muted-foreground @3xl/page:contents @3xl/page:text-sm">
                <span className="font-mono">
                  <span className="sr-only">
                    {t("sessions.fields.profile")}{" "}
                  </span>
                  {row.profile}
                </span>
                <span className="font-mono @3xl/page:text-right">
                  <span className="sr-only">
                    {t("sessions.fields.context")}{" "}
                  </span>
                  {row.context}
                </span>
              </p>
              <p className="col-start-3 row-start-1 text-sm whitespace-nowrap text-muted-foreground @3xl/page:col-start-auto @3xl/page:row-start-auto @3xl/page:text-right">
                <span className="sr-only">{t("sessions.fields.since")} </span>
                {row.since}
              </p>
              <SharedWork
                notes={row.shared}
                className="col-span-2 col-start-2"
              />
              <RunningSubagents
                subagents={row.subagents}
                className="col-span-full col-start-2"
              />
            </li>
          ))}
        </ul>
      </section>
    );
  });
}
