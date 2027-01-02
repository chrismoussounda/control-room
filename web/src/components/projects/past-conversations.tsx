import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { SectionHeading } from "@/components/layout/section-heading";
import { Button } from "@/components/ui/button";
import { useConversations } from "@/hooks/use-conversations";
import { useNow } from "@/hooks/use-now";
import { useSinceLabel } from "@/hooks/use-since-label";
import { thousands } from "@/lib/format";

const shownAtFirst = 3;

export function PastConversations({
  machineId,
  project,
}: {
  machineId: string;
  project: string;
}) {
  const { t } = useTranslation();
  const now = useNow(60_000);
  const sinceLabel = useSinceLabel();
  const past = useConversations(machineId, project);
  const [all, setAll] = useState(false);
  const [choosing, setChoosing] = useState<string>();
  const { conversations } = past;
  if (conversations.length === 0 && !past.failed) return null;

  return (
    <section aria-labelledby="past-title">
      <SectionHeading
        id="past-title"
        title={t("projects.past.title")}
        count={conversations.length}
      />
      {past.failed && (
        <p role="status" className="py-3 text-sm text-muted-foreground">
          {t("projects.past.failed")}
        </p>
      )}
      <ul aria-labelledby="past-title">
        {conversations.slice(0, all ? undefined : shownAtFirst).map((one) => {
          const tokens = thousands(one.tokens);
          const { profile, handOver } = one.advice;
          const busy = !profile || past.resuming !== undefined;
          const open = choosing === one.id;
          return (
            <li key={one.id} className="border-b py-2">
              <div className="flex items-center gap-3">
                <div className="min-w-0 flex-1">
                  <Link
                    to="/machines/$machineId/sessions/$id"
                    params={{ machineId, id: one.id }}
                    state={{ title: one.title }}
                    className="relative -my-2.5 block py-2.5 underline-offset-4 hover:underline"
                  >
                    <span className="line-clamp-2 break-words">
                      {one.title}
                    </span>
                  </Link>
                  <p className="text-sm break-words text-muted-foreground">
                    {[
                      sinceLabel(now, one.at),
                      tokens && t("projects.past.tokens", { tokens }),
                    ]
                      .filter(Boolean)
                      .join(" · ")}
                    {" · "}
                    {profile ? (
                      <span className="whitespace-nowrap">{profile}</span>
                    ) : (
                      t("projects.past.noRoom")
                    )}
                  </p>
                </div>
                <Button
                  variant="outline"
                  className="h-11 shrink-0 px-3"
                  aria-label={t("projects.past.resumeOne", {
                    title: one.title,
                  })}
                  aria-expanded={handOver ? open : undefined}
                  disabled={busy}
                  onClick={() =>
                    handOver
                      ? setChoosing(open ? undefined : one.id)
                      : past.resume(one, false)
                  }
                >
                  {t(
                    past.resuming === one.id
                      ? "projects.past.resuming"
                      : "projects.past.resume",
                  )}
                </Button>
              </div>
              {open && handOver && (
                <div className="pt-2">
                  <p className="text-sm">{t("projects.past.long")}</p>
                  <div className="flex flex-wrap gap-2 pt-2">
                    <Button
                      className="h-11 flex-1"
                      disabled={busy}
                      onClick={() => past.resume(one, true)}
                    >
                      {t("projects.past.handOver")}
                    </Button>
                    <Button
                      variant="outline"
                      className="h-11 flex-1"
                      disabled={busy}
                      onClick={() => past.resume(one, false)}
                    >
                      {t("projects.past.resumeAll")}
                    </Button>
                  </div>
                </div>
              )}
              {past.failure && past.failedOn === one.id && (
                <p role="alert" className="pt-1 text-sm text-destructive">
                  {t(`projects.past.failure.${past.failure}`)}
                </p>
              )}
            </li>
          );
        })}
      </ul>
      {!all && conversations.length > shownAtFirst && (
        <button
          type="button"
          className="min-h-11 text-sm font-semibold underline underline-offset-4"
          onClick={() => setAll(true)}
        >
          {t("projects.past.all", { count: conversations.length })}
        </button>
      )}
    </section>
  );
}
