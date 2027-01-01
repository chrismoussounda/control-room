import { useState } from "react";
import { useTranslation } from "react-i18next";
import { PageHead } from "@/components/layout/page-head";
import { MessageMarkdown } from "@/components/sessions/message-markdown";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useFile } from "@/hooks/use-files";
import { useSizeLabel } from "@/hooks/use-size-label";
import type { FilePlace } from "@/lib/api";
import { isMarkdown, lastName, linesOf } from "@/lib/file-view";

export function FileScreen({ file }: { file: FilePlace }) {
  const { t } = useTranslation();
  const sizeLabel = useSizeLabel();
  const { content, picture, size, isPending, failure, download } =
    useFile(file);
  const [pages, setPages] = useState(1);
  const text =
    content?.kind === "text" ? linesOf(content.text, pages) : undefined;

  return (
    <div className="pb-10">
      <PageHead
        back={t("terminals.back")}
        parent="/projects"
        oneLine
        title={lastName(file.at)}
        note={
          <p className="truncate text-sm text-muted-foreground">
            {[file.project, ...file.at.split("/").slice(0, -1)].join(" / ")}
            {size !== undefined && ` · ${sizeLabel(size)}`}
          </p>
        }
      >
        {content && (
          <button
            type="button"
            className="min-h-11 text-sm font-semibold underline underline-offset-4"
            onClick={download}
          >
            {t("files.download")}
          </button>
        )}
      </PageHead>
      {isPending && (
        <div role="status" aria-label={t("files.loading")} className="pt-6">
          <Skeleton className="h-12 w-full rounded-none" />
        </div>
      )}
      {failure && (
        <p role="alert" className="py-4 font-semibold text-destructive">
          {t(
            `files.unreadable.${failure === "big" || failure === "name" ? failure : "failed"}`,
          )}
        </p>
      )}
      {picture && (
        <img
          src={picture}
          alt={lastName(file.at)}
          className="mx-auto mt-4"
          onLoad={() => URL.revokeObjectURL(picture)}
        />
      )}
      {content?.kind === "other" && (
        <p className="py-6 text-sm text-muted-foreground">{t("files.other")}</p>
      )}
      {text && isMarkdown(file.at) && (
        <div className="pt-4">
          <MessageMarkdown text={text.shown.join("\n")} />
        </div>
      )}
      {text && !isMarkdown(file.at) && (
        <ol className="-mx-4 mt-3 overflow-x-auto font-mono text-xs leading-5 md:mx-0">
          {text.shown.map((line, index) => (
            <li key={index} className="flex w-max min-w-full">
              <span
                aria-hidden
                className="sticky left-0 w-11 shrink-0 bg-background pr-2 text-right text-muted-foreground select-none"
              >
                {index + 1}
              </span>
              <code className="pr-4 whitespace-pre">{line}</code>
            </li>
          ))}
        </ol>
      )}
      {text && text.left > 0 && (
        <Button
          variant="outline"
          className="mt-4 h-11 w-full"
          onClick={() => setPages(pages + 1)}
        >
          {t("files.more", { count: text.left })}
        </Button>
      )}
    </div>
  );
}
