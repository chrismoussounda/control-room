import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import type { useSessionGroups } from "@/hooks/use-session-groups";
import { cn } from "@/lib/utils";
import { SessionMark } from "./session-mark";

export const mostSubagents = 4;

type Row = ReturnType<typeof useSessionGroups>[number]["rows"][number];

export function MoreSubagents({
  count,
  className,
}: {
  count: number;
  className?: string;
}) {
  const { t } = useTranslation();
  if (count <= 0) return null;
  return (
    <li className={cn("text-muted-foreground", className)}>
      {t("subagents.more", { count })}
    </li>
  );
}

export function RunningSubagents({
  subagents,
  className,
}: {
  subagents: Row["subagents"];
  className?: string;
}) {
  const { t } = useTranslation();
  if (subagents.length === 0) return null;
  return (
    <ul aria-label={t("subagents.title")} className={cn("text-sm", className)}>
      {subagents.slice(0, mostSubagents).map(({ id, name, conversation }) => (
        <li key={id}>
          <Link
            to="/machines/$machineId/subagents/$id"
            params={conversation}
            state={{ title: name }}
            className="flex min-h-9 items-center gap-2.5 underline-offset-4 hover:underline pointer-coarse:min-h-11"
          >
            <SessionMark group="active" />
            <span className="min-w-0 truncate">{name}</span>
          </Link>
        </li>
      ))}
      <MoreSubagents count={subagents.length - mostSubagents} />
    </ul>
  );
}
