import { useTranslation } from "react-i18next";
import { SectionHeading } from "@/components/layout/section-heading";
import type { useSessionGroups } from "@/hooks/use-session-groups";
import type { SessionGroup } from "@/lib/session-order";
import { cn } from "@/lib/utils";

const marks: Record<SessionGroup, string> = {
  waiting: "bg-primary",
  active: "rounded-full bg-running",
  idle: "border border-muted-foreground",
};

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
              className="grid grid-cols-[0.5rem_minmax(0,1fr)] items-baseline gap-x-3 gap-y-1 border-b py-3 md:grid-cols-[0.5rem_minmax(0,1fr)_11rem_4rem_6rem]"
            >
              <span
                aria-hidden
                className={cn("size-2 self-center", marks[group])}
              />
              <p className="min-w-0 break-words">
                <span
                  className={cn(
                    "font-semibold",
                    waiting && "font-heading text-lg",
                  )}
                >
                  {row.name}
                </span>
                <span
                  className={cn(
                    waiting ? "block" : "ml-3 text-muted-foreground",
                  )}
                >
                  {row.detail}
                </span>
                {row.machine && (
                  <span className="ml-3 text-sm text-muted-foreground">
                    <span className="sr-only">
                      {t("sessions.fields.machine")}{" "}
                    </span>
                    {row.machine}
                  </span>
                )}
                {row.folder && (
                  <span className="ml-3 font-mono text-sm text-muted-foreground">
                    {row.folder}
                  </span>
                )}
              </p>
              <p className="col-start-2 flex flex-wrap gap-x-4 text-sm text-muted-foreground md:contents">
                <span className="font-mono">
                  <span className="sr-only">
                    {t("sessions.fields.profile")}{" "}
                  </span>
                  {row.profile}
                </span>
                <span className="font-mono md:text-right">
                  <span className="sr-only">
                    {t("sessions.fields.context")}{" "}
                  </span>
                  {row.context}
                </span>
                <span className="md:text-right">
                  <span className="sr-only">{t("sessions.fields.since")} </span>
                  {row.since}
                </span>
              </p>
            </li>
          ))}
        </ul>
      </section>
    );
  });
}
