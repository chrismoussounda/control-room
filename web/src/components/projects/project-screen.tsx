import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { SectionHeading } from "@/components/layout/section-heading";
import { MessageMarkdown } from "@/components/sessions/message-markdown";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useNow } from "@/hooks/use-now";
import { useProject } from "@/hooks/use-projects";
import { useSinceLabel } from "@/hooks/use-since-label";
import { folderName } from "@/lib/format";
import { Pulls } from "./pulls";
import { Repositories } from "./repositories";

export function ProjectScreen({
  machineId,
  name,
}: {
  machineId: string;
  name: string;
}) {
  const { t } = useTranslation();
  const [whole, setWhole] = useState(false);
  const { project, pulls, pullsFailed, sessions, handoff, isPending, isError } =
    useProject(machineId, name);
  const now = useNow(60_000);
  const sinceLabel = useSinceLabel();
  const found = handoff?.current.title;

  return (
    <div className="pb-10">
      <Link
        to="/projects"
        className="inline-block min-h-11 pt-3 text-sm text-muted-foreground underline underline-offset-4"
      >
        {t("projects.back")}
      </Link>
      <h1 className="pt-2 pb-1 font-heading text-2xl font-semibold break-words">
        {name}
      </h1>
      {project && <Repositories repositories={project.repositories} />}

      {sessions.length > 0 && (
        <section aria-labelledby="open-title">
          <SectionHeading
            id="open-title"
            title={t("projects.sessions")}
            count={sessions.length}
          />
          <ul aria-labelledby="open-title">
            {sessions.map((session) => (
              <li key={session.id} className="border-b">
                <Link
                  to="/machines/$machineId/sessions/$id"
                  params={{ machineId, id: session.id }}
                  className="block py-3 break-words underline-offset-4 hover:underline"
                >
                  {session.name || folderName(session.cwd)}
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}

      {(pulls.length > 0 || pullsFailed) && (
        <section aria-labelledby="pulls-title">
          <SectionHeading id="pulls-title" title={t("projects.pulls")} />
          {pullsFailed && (
            <p role="status" className="py-3 text-sm text-muted-foreground">
              {t("projects.pullsFailed")}
            </p>
          )}
          <Pulls pulls={pulls} />
        </section>
      )}

      <section aria-labelledby="handoff-title">
        <SectionHeading id="handoff-title" title={t("projects.left")} />
        {isPending && (
          <div
            role="status"
            aria-label={t("projects.loading")}
            className="pt-6"
          >
            <Skeleton className="h-12 w-full rounded-none" />
          </div>
        )}
        {isError && (
          <p role="alert" className="py-4 font-semibold text-destructive">
            {t("projects.handoffFailed")}
          </p>
        )}
        {handoff && (
          <>
            <p className="py-3 text-sm break-words text-muted-foreground">
              {handoff.file} · {sinceLabel(now, handoff.at)}
            </p>
            {!whole && found && (
              <>
                <h3 className="pb-2 font-semibold break-words">{found}</h3>
                <MessageMarkdown text={handoff.current.text} />
              </>
            )}
            {!whole && !found && <p>{t("projects.noSection")}</p>}
            {whole && <MessageMarkdown text={handoff.whole} />}
            <Button
              variant="outline"
              className="mt-6 h-11"
              onClick={() => setWhole(!whole)}
            >
              {t(whole ? "projects.showLeft" : "projects.showWhole")}
            </Button>
          </>
        )}
      </section>
    </div>
  );
}
