import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { PageHead } from "@/components/layout/page-head";
import { Skeleton } from "@/components/ui/skeleton";
import { useNow } from "@/hooks/use-now";
import { useProjects } from "@/hooks/use-projects";
import { useSinceLabel } from "@/hooks/use-since-label";
import { Repositories } from "./repositories";

export function ProjectsScreen() {
  const { t } = useTranslation();
  const { projects, several, isPending, unread, pullsFailed } = useProjects();
  const now = useNow(60_000);
  const sinceLabel = useSinceLabel();

  return (
    <div className="pb-10">
      <section aria-labelledby="projects-title">
        <PageHead
          id="projects-title"
          to="/"
          back={t("terminals.back")}
          count={isPending ? undefined : projects.length}
        >
          {t("projects.title")}
        </PageHead>
        {isPending && (
          <div
            role="status"
            aria-label={t("projects.loading")}
            className="pt-6"
          >
            <Skeleton className="h-12 w-full rounded-none" />
          </div>
        )}
        {unread.map((machine) => (
          <p
            key={machine.id}
            role="alert"
            className="py-3 text-sm font-semibold text-destructive"
          >
            {t("projects.unread", { machine: machine.name })}
          </p>
        ))}
        {pullsFailed && (
          <p role="status" className="py-3 text-sm text-muted-foreground">
            {t("projects.pullsFailed")}
          </p>
        )}
        {!isPending && unread.length === 0 && projects.length === 0 && (
          <p className="py-6 text-sm text-muted-foreground">
            {t("projects.none")}
          </p>
        )}
        {projects.length > 0 && (
          <ul aria-labelledby="projects-title">
            {projects.map((project) => {
              const failed = project.pulls.some(
                ({ checks }) => checks === "failed",
              );
              return (
                <li
                  key={`${project.places[0].machine.id}/${project.name}`}
                  className="border-b py-3"
                >
                  <div className="flex items-baseline gap-x-4">
                    <Link
                      to="/machines/$machineId/projects/$name"
                      params={{
                        machineId: project.places[0].machine.id,
                        name: project.name,
                      }}
                      className="min-w-0 flex-1 py-2 font-semibold break-words underline-offset-4 hover:underline"
                    >
                      {project.name}
                    </Link>
                    <span className="text-sm whitespace-nowrap text-muted-foreground">
                      {sinceLabel(now, project.places[0].handoffAt)}
                    </span>
                  </div>
                  <p className="flex flex-wrap gap-x-4 text-sm text-muted-foreground empty:hidden">
                    {project.open > 0 && (
                      <span className="text-foreground">
                        {t("projects.open", { count: project.open })}
                      </span>
                    )}
                    {project.pulls.length > 0 && (
                      <span>
                        {t("projects.pullCount", {
                          count: project.pulls.length,
                        })}
                      </span>
                    )}
                    {failed && (
                      <strong className="font-semibold text-destructive">
                        {t("projects.checks.failed")}
                      </strong>
                    )}
                  </p>
                  <ul className="grid gap-1 pt-1 sm:grid-cols-2">
                    {project.places.map(({ machine, repositories }) => (
                      <li key={machine.id} className="flex gap-x-3 text-sm">
                        {several && (
                          <span className="w-20 shrink-0 truncate">
                            {machine.name}
                          </span>
                        )}
                        <div className="min-w-0 flex-1">
                          <Repositories repositories={repositories} />
                        </div>
                      </li>
                    ))}
                  </ul>
                </li>
              );
            })}
          </ul>
        )}
      </section>
    </div>
  );
}
