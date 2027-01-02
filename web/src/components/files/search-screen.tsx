import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { PageHead } from "@/components/layout/page-head";
import { Skeleton } from "@/components/ui/skeleton";
import { useSearch } from "@/hooks/use-search";
import { SearchForm } from "./search-form";

export function SearchScreen({
  machine,
  project,
  text,
}: {
  machine: string;
  project: string;
  text: string;
}) {
  const { t } = useTranslation();
  const { files, cut, isPending, isError } = useSearch(machine, project, text);

  return (
    <div className="pb-10">
      <PageHead
        oneLine
        title={text}
        note={
          <p className="truncate text-sm text-muted-foreground">{project}</p>
        }
      />
      <SearchForm machine={machine} project={project} text={text} />
      {isPending && (
        <div role="status" aria-label={t("files.searching")} className="pt-6">
          <Skeleton className="h-12 w-full rounded-none" />
        </div>
      )}
      {isError && (
        <p role="alert" className="py-4 font-semibold text-destructive">
          {t("files.searchFailed")}
        </p>
      )}
      {files?.length === 0 && !cut && (
        <p className="py-6 text-sm text-muted-foreground">
          {t("files.notFound")}
        </p>
      )}
      {files?.map(({ file, lines }) => (
        <section key={file} aria-label={file} className="border-b py-3">
          <h2 className="text-sm font-semibold break-all">{file}</h2>
          <ul>
            {lines.map(({ line, text: found }) => (
              <li key={line}>
                <Link
                  to="/machines/$machineId/files/$name"
                  params={{ machineId: machine, name: project }}
                  search={{ file, line }}
                  className="flex min-h-11 items-center gap-3 font-mono text-xs underline-offset-4 hover:underline"
                >
                  <span className="w-9 shrink-0 text-right text-muted-foreground">
                    {line}
                  </span>
                  <span className="line-clamp-3 min-w-0 flex-1 break-all">
                    {found}
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        </section>
      ))}
      {cut && (
        <p className="py-3 text-sm text-muted-foreground">
          {t("files.searchCut")}
        </p>
      )}
    </div>
  );
}
