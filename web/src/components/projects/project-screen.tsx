import { Link } from "@tanstack/react-router";
import { ChevronRight, FileDiff, FolderOpen } from "lucide-react";
import { useTranslation } from "react-i18next";
import { PageHead } from "@/components/layout/page-head";
import { SectionHeading } from "@/components/layout/section-heading";
import { Skeleton } from "@/components/ui/skeleton";
import { useNow } from "@/hooks/use-now";
import { useProject } from "@/hooks/use-projects";
import { useSinceLabel } from "@/hooks/use-since-label";
import { folderName } from "@/lib/format";
import { HandoffReader } from "./handoff-reader";
import { NewSession } from "./new-session";
import { PastConversations } from "./past-conversations";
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
  const {
    places,
    place,
    pulls,
    pullsFailed,
    sessions,
    handoff,
    isPending,
    isError,
  } = useProject(machineId, name);
  const now = useNow(60_000);
  const sinceLabel = useSinceLabel();

  return (
    <div className="pb-10">
      <PageHead title={name} />
      {places.length > 1 && (
        <nav
          aria-label={t("projects.places")}
          className="flex gap-2 overflow-x-auto pt-4 pb-2"
        >
          {places.map(({ machine, handoffAt, name: at }) => (
            <Link
              key={machine.id}
              to="/machines/$machineId/projects/$name"
              params={{ machineId: machine.id, name: at }}
              replace
              className="flex min-h-11 flex-1 flex-col justify-center border px-3 py-1 whitespace-nowrap aria-[current=page]:border-primary aria-[current=page]:bg-primary/10"
            >
              <span className="font-semibold">{machine.name}</span>
              <span className="text-sm text-muted-foreground">
                {sinceLabel(now, handoffAt)}
              </span>
            </Link>
          ))}
        </nav>
      )}
      {place && (
        <div className="pt-4">
          <Repositories repositories={place.repositories} />
          <Link
            to="/machines/$machineId/files/$name"
            params={{ machineId, name }}
            className="mt-3 flex min-h-12 items-center gap-3 border px-3"
          >
            <FolderOpen aria-hidden className="size-5 text-primary" />
            <span className="flex-1 font-semibold">{t("files.title")}</span>
            <ChevronRight
              aria-hidden
              className="size-4 text-muted-foreground"
            />
          </Link>
          <Link
            to="/machines/$machineId/changes/$name"
            params={{ machineId, name }}
            className="mt-3 flex min-h-12 items-center gap-3 border px-3"
          >
            <FileDiff aria-hidden className="size-5 text-primary" />
            <span className="flex-1 font-semibold">{t("changes.title")}</span>
            <ChevronRight
              aria-hidden
              className="size-4 text-muted-foreground"
            />
          </Link>
          <NewSession
            key={machineId}
            machineId={machineId}
            folder={place.folder}
          />
        </div>
      )}

      {sessions.length > 0 && (
        <section aria-labelledby="open-title">
          <SectionHeading
            id="open-title"
            title={t("projects.sessions")}
            count={sessions.length}
          />
          <ul aria-labelledby="open-title">
            {sessions.map(({ session, machine }) => (
              <li key={session.id} className="border-b">
                <Link
                  to="/machines/$machineId/sessions/$id"
                  params={{ machineId: machine.id, id: session.id }}
                  className="block py-3 break-words underline-offset-4 hover:underline"
                >
                  {session.name || folderName(session.cwd)}
                  {places.length > 1 && (
                    <span className="block text-sm text-muted-foreground">
                      {machine.name}
                    </span>
                  )}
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

      {place && (
        <PastConversations
          key={machineId}
          machineId={machineId}
          project={name}
        />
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
            <HandoffReader key={handoff.file} handoff={handoff} />
          </>
        )}
      </section>
    </div>
  );
}
