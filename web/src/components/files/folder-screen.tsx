import { Link } from "@tanstack/react-router";
import { ChevronRight, FileText, Folder } from "lucide-react";
import { useRef } from "react";
import { useTranslation } from "react-i18next";
import { PageHead } from "@/components/layout/page-head";
import { Skeleton } from "@/components/ui/skeleton";
import { useFolder } from "@/hooks/use-files";
import { useNow } from "@/hooks/use-now";
import { useSinceLabel } from "@/hooks/use-since-label";
import { useSizeLabel } from "@/hooks/use-size-label";
import type { FilePlace } from "@/lib/api";
import { joinPath, lastName } from "@/lib/file-view";
import { SearchForm } from "./search-form";

export function FolderScreen({ folder }: { folder: FilePlace }) {
  const { t } = useTranslation();
  const { entries, cut, isPending, isError, send, isSending, outcome } =
    useFolder(folder);
  const now = useNow(60_000);
  const sinceLabel = useSinceLabel();
  const sizeLabel = useSizeLabel();
  const input = useRef<HTMLInputElement>(null);
  const { machine, project, at } = folder;

  return (
    <div className="pb-10">
      <PageHead
        oneLine
        title={at ? lastName(at) : t("files.title")}
        note={
          <p className="truncate text-sm text-muted-foreground">
            {[project, ...at.split("/").slice(0, -1)]
              .filter(Boolean)
              .join(" / ")}
          </p>
        }
      >
        <input
          ref={input}
          type="file"
          multiple
          hidden
          aria-label={t("files.choose")}
          onChange={(event) => {
            send([...(event.target.files ?? [])]);
            event.target.value = "";
          }}
        />
        <button
          type="button"
          className="min-h-11 text-sm font-semibold underline underline-offset-4 disabled:opacity-50"
          disabled={isSending}
          onClick={() => input.current?.click()}
        >
          {t(isSending ? "files.sending" : "files.send")}
        </button>
      </PageHead>
      {!at && <SearchForm machine={machine} project={project} />}
      {outcome && outcome.sent > 0 && (
        <p role="status" className="pt-3 text-sm">
          {t("files.sent", { count: outcome.sent })}
        </p>
      )}
      {outcome?.refused.map(({ name, why }) => (
        <p
          key={name}
          role="alert"
          className="pt-3 text-sm break-words text-destructive"
        >
          {t(`files.refused.${why}`, { name })}
        </p>
      ))}
      {isPending && (
        <div role="status" aria-label={t("files.loading")} className="pt-6">
          <Skeleton className="h-12 w-full rounded-none" />
        </div>
      )}
      {isError && (
        <p role="alert" className="py-4 font-semibold text-destructive">
          {t("files.failed")}
        </p>
      )}
      {entries?.length === 0 && (
        <p className="py-6 text-sm text-muted-foreground">{t("files.empty")}</p>
      )}
      {entries && entries.length > 0 && (
        <ul aria-label={at || project}>
          {entries.map((entry) => {
            const Icon = entry.folder ? Folder : FileText;
            return (
              <li key={entry.name} className="border-b">
                <Link
                  to="/machines/$machineId/files/$name"
                  params={{ machineId: machine, name: project }}
                  search={
                    entry.folder
                      ? { at: joinPath(at, entry.name) }
                      : { file: joinPath(at, entry.name) }
                  }
                  className="flex min-h-12 items-center gap-3 py-2"
                >
                  <Icon
                    aria-hidden
                    className={`size-5 shrink-0 ${entry.folder ? "text-primary" : "text-muted-foreground"}`}
                  />
                  <span className="min-w-0 flex-1 break-words">
                    {entry.name}
                  </span>
                  {entry.folder ? (
                    <ChevronRight
                      aria-hidden
                      className="size-4 shrink-0 text-muted-foreground"
                    />
                  ) : (
                    <span className="shrink-0 text-right text-xs text-muted-foreground">
                      {sizeLabel(entry.size)}
                      <span className="block">{sinceLabel(now, entry.at)}</span>
                    </span>
                  )}
                </Link>
              </li>
            );
          })}
        </ul>
      )}
      {cut && (
        <p className="py-3 text-sm text-muted-foreground">{t("files.cut")}</p>
      )}
    </div>
  );
}
