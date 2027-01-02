import { useState } from "react";
import { useTranslation } from "react-i18next";
import { PageHead } from "@/components/layout/page-head";
import { MessageMarkdown } from "@/components/sessions/message-markdown";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useFile } from "@/hooks/use-files";
import { useSizeLabel } from "@/hooks/use-size-label";
import type { FilePlace } from "@/lib/api";
import {
  isMarkdown,
  lastName,
  linesOf,
  rangeAround,
  withMoreAfter,
  withMoreBefore,
} from "@/lib/file-view";

const showLine = (element: HTMLElement | null) =>
  element?.scrollIntoView({ block: "center" });

export function FileScreen({ file, line }: { file: FilePlace; line?: number }) {
  const { t } = useTranslation();
  const sizeLabel = useSizeLabel();
  const { content, picture, size, isPending, failure, download } =
    useFile(file);
  const [range, setRange] = useState(() => rangeAround(line));
  const text =
    content?.kind === "text" ? linesOf(content.text, range) : undefined;

  const asPage = isMarkdown(file.at) && !line;

  return (
    <div className="pb-10">
      <PageHead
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
      {text && asPage && (
        <div className="pt-4">
          <MessageMarkdown
            text={text.shown.map((one) => one.text).join("\n")}
          />
        </div>
      )}
      {text && text.before > 0 && (
        <Button
          variant="outline"
          className="mt-4 h-11 w-full"
          onClick={() => setRange(withMoreBefore)}
        >
          {t("files.before", { count: text.before })}
        </Button>
      )}
      {text && !asPage && (
        <ol className="-mx-4 mt-3 overflow-x-auto font-mono text-xs leading-5 @3xl/page:mx-0">
          {text.shown.map(({ number, text: content }) => (
            <li
              key={number}
              ref={number === line ? showLine : undefined}
              aria-current={number === line || undefined}
              className="flex w-max min-w-full aria-[current=true]:bg-primary/15"
            >
              <span
                aria-hidden
                className="sticky left-0 w-11 shrink-0 bg-background pr-2 text-right text-muted-foreground select-none"
              >
                {number}
              </span>
              <code className="pr-4 whitespace-pre">{content}</code>
            </li>
          ))}
        </ol>
      )}
      {text && text.left > 0 && (
        <Button
          variant="outline"
          className="mt-4 h-11 w-full"
          onClick={() => setRange(withMoreAfter)}
        >
          {t("files.more", { count: text.left })}
        </Button>
      )}
    </div>
  );
}
