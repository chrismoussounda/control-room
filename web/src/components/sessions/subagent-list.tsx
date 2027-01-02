import { Link } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";
import { useTranslation } from "react-i18next";
import { useNow } from "@/hooks/use-now";
import { useSinceLabel } from "@/hooks/use-since-label";
import { subagentAddress } from "@/lib/subagent-place";
import type { SubagentReport } from "@/lib/subagent-schema";
import { SessionMark } from "./session-mark";

const clockTick = 30_000;

export function SubagentList({
  machineId,
  session,
  subagents,
}: {
  machineId: string;
  session: string;
  subagents: SubagentReport[];
}) {
  const { t } = useTranslation();
  const now = useNow(clockTick);
  const sinceLabel = useSinceLabel();
  if (subagents.length === 0) return null;
  const running = subagents.filter(({ state }) => state === "running").length;

  return (
    <details className="group/subagents basis-full text-sm group-data-back/head:pl-3">
      <summary className="flex min-h-9 cursor-pointer items-center gap-2 pointer-coarse:min-h-11">
        <ChevronRight
          aria-hidden
          className="size-4 shrink-0 text-muted-foreground group-open/subagents:rotate-90"
        />
        {t("subagents.title")}
        <span className="text-muted-foreground">
          {running > 0
            ? t("subagents.running", { count: running })
            : subagents.length}
        </span>
      </summary>
      <ul
        aria-label={t("subagents.title")}
        className="max-h-[40vh] overflow-y-auto pb-2"
      >
        {subagents.map(({ id, description, type, state, lastAt }) => (
          <li key={id}>
            <Link
              to="/machines/$machineId/subagents/$id"
              params={{
                machineId,
                id: subagentAddress({ session, subagent: id }),
              }}
              state={{ title: description }}
              className="grid min-h-9 grid-cols-[1rem_minmax(0,1fr)_auto] items-center gap-x-2 hover:bg-muted pointer-coarse:min-h-11"
            >
              <SessionMark
                group={state === "running" ? "active" : "idle"}
                className="justify-self-center"
              />
              <span className="truncate" title={description}>
                <span className="font-semibold">
                  {description || t("subagents.one")}
                </span>{" "}
                <span className="text-muted-foreground">{type}</span>
              </span>
              <span className="text-xs whitespace-nowrap text-muted-foreground">
                {t(`subagents.state.${state}`)}
                {state !== "running" && ` · ${sinceLabel(now, lastAt)}`}
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </details>
  );
}
