import { Link } from "@tanstack/react-router";
import { Plus } from "lucide-react";
import { Fragment, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { HubUnreachable } from "@/components/layout/hub-unreachable";
import { SessionMark } from "@/components/sessions/session-mark";
import { SharedWork } from "@/components/sessions/shared-work";
import { useApprovals } from "@/hooks/use-approvals";
import { useBrowserSpaces, useSpaceLabel } from "@/hooks/use-browser-spaces";
import { useDeskActions, useVisibleTabs } from "@/hooks/use-desk";
import { useMachineScope } from "@/hooks/use-machines";
import { useSessionGroups } from "@/hooks/use-session-groups";
import { useSessions } from "@/hooks/use-sessions";
import { useLooseTerminals } from "@/hooks/use-terminals";
import { cn } from "@/lib/utils";
import {
  MoreSubagents,
  mostSubagents,
} from "@/components/sessions/running-subagents";
import { ColumnRow } from "./column-row";
import { SideBySide } from "./side-by-side";

function Part({
  id,
  title,
  count,
  accent = false,
  action,
  children,
}: {
  id: string;
  title: string;
  count?: number;
  accent?: boolean;
  action?: ReactNode;
  children?: ReactNode;
}) {
  return (
    <section aria-labelledby={id} className="pb-3">
      <div className="flex min-h-9 items-center gap-2 px-3">
        <h2
          id={id}
          className={cn(
            "font-heading text-sm font-semibold italic",
            accent && "text-primary",
          )}
        >
          {title}
        </h2>
        {count !== undefined && (
          <span className="font-mono text-xs text-muted-foreground">
            {count}
          </span>
        )}
        {action}
      </div>
      <ul aria-labelledby={id}>{children}</ul>
    </section>
  );
}

const join = (...parts: (string | false | undefined)[]) =>
  parts.filter(Boolean).join(" · ");

export function DeskColumn() {
  const { t } = useTranslation();
  const { several, machines } = useMachineScope();
  const sessions = useSessions();
  const groups = useSessionGroups(sessions.data, several);
  const approvals = useApprovals();
  const terminals = useLooseTerminals();
  const spaces = useBrowserSpaces();
  const spaceLabel = useSpaceLabel();
  const visible = useVisibleTabs();
  const { openStart } = useDeskActions();

  return (
    <nav
      aria-label={t("desk.column")}
      className="h-full overflow-x-hidden overflow-y-auto"
    >
      <div className="flex min-h-12 flex-wrap items-center justify-between gap-x-3 px-3 py-1.5">
        <p className="text-sm text-muted-foreground">
          {t("sessions.subtitle", { count: sessions.data?.length ?? 0 })}
        </p>
        <SideBySide />
      </div>
      {sessions.isError && (
        <div className="px-3">
          <HubUnreachable retry={sessions.retry} />
        </div>
      )}
      {approvals.length > 0 && (
        <Part id="desk-approvals" title={t("approvals.title")} accent>
          {approvals.map((approval) => (
            <li key={approval.id}>
              <Link
                to="/machines/$machineId/approvals/$id"
                params={approval.params}
                className="block border-l-2 border-transparent py-2 pr-3 pl-7 text-sm hover:bg-muted aria-[current=page]:border-primary aria-[current=page]:bg-muted"
              >
                <span className="line-clamp-2 font-semibold">
                  <span className="text-primary">
                    {t(`approvals.actions.${approval.action}`)}
                  </span>{" "}
                  {approval.title}
                </span>
                <span className="block truncate text-xs text-muted-foreground">
                  {join(approval.place, approval.since)}
                </span>
              </Link>
            </li>
          ))}
        </Part>
      )}
      {groups.map(({ group, title, rows }) => (
        <Part
          key={group}
          id={`desk-${group}`}
          title={title}
          count={rows.length}
          accent={group === "waiting"}
        >
          {rows.map((row) => (
            <Fragment key={row.key}>
              <ColumnRow
                kind="sessions"
                {...row.conversation}
                name={row.name}
                mark={<SessionMark group={group} />}
                aside={row.since}
                visible={visible}
              >
                <span className="block truncate">
                  {group === "waiting" && (
                    <span className="text-foreground">{row.detail} · </span>
                  )}
                  {join(row.folder, row.machine, row.profile)}
                </span>
                <SharedWork
                  notes={row.shared.filter(({ clash }) => clash)}
                  className="truncate text-xs"
                />
              </ColumnRow>
              {row.subagents.slice(0, mostSubagents).map((subagent) => (
                <ColumnRow
                  key={subagent.id}
                  kind="subagents"
                  {...subagent.conversation}
                  name={subagent.name}
                  mark={<SessionMark group="active" />}
                  visible={visible}
                  nested
                />
              ))}
              <MoreSubagents
                count={row.subagents.length - mostSubagents}
                className="list-none pb-1 pl-12 text-xs"
              />
            </Fragment>
          ))}
        </Part>
      ))}
      {machines.length > 0 && (
        <Part
          id="desk-terminals"
          title={t("terminals.title")}
          action={
            <button
              type="button"
              aria-label={t("terminals.new")}
              title={t("terminals.new")}
              className="ml-auto flex size-8 items-center justify-center text-muted-foreground hover:text-foreground"
              onClick={() => openStart()}
            >
              <Plus aria-hidden className="size-4" />
            </button>
          }
        >
          {terminals.map((terminal) => (
            <ColumnRow
              key={`${terminal.machine.id}/${terminal.id}`}
              kind="terminals"
              machineId={terminal.machine.id}
              id={terminal.id}
              name={terminal.title}
              aside={
                terminal.exited
                  ? t("terminals.exited", { code: terminal.exitCode })
                  : several && terminal.machine.name
              }
              visible={visible}
            />
          ))}
        </Part>
      )}
      {spaces.length > 0 && (
        <Part id="desk-browser" title={t("browser.title")}>
          {spaces.map((space) => {
            const { title, site } = spaceLabel(space);
            return (
              <ColumnRow
                key={`${space.machine.id}/${space.id}`}
                kind="browser"
                machineId={space.machine.id}
                id={space.id}
                name={title}
                aside={several && space.machine.name}
                visible={visible}
              >
                <span className="block truncate">
                  {space.yours && (
                    <strong className="text-primary">
                      {t("browser.yours")} ·{" "}
                    </strong>
                  )}
                  {site}
                </span>
              </ColumnRow>
            );
          })}
        </Part>
      )}
    </nav>
  );
}
