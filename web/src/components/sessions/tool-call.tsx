import { useTranslation } from "react-i18next";
import { CopyPanel } from "@/components/layout/copy-button";
import type { ConversationEntry } from "@/lib/conversation";
import {
  firstLines,
  textLines,
  toolView,
  type ToolView,
} from "@/lib/tool-view";
import type { ConversationSource } from "@/lib/api";
import { cn } from "@/lib/utils";
import { DiffLines } from "./diff-lines";
import { Elapsed } from "./elapsed";
import { Cut } from "./message-notes";
import { terminal } from "./styles";

const panel =
  "max-h-96 min-h-11 overflow-auto bg-muted p-3 pr-12 font-mono text-xs break-words whitespace-pre-wrap";
const outputPreview = 3;
const diffPreview = 8;

const todoMarks = {
  completed: { mark: "☒", label: "done" },
  in_progress: { mark: "◐", label: "inProgress" },
  pending: { mark: "☐", label: "toDo" },
} as const;

type Props = ConversationEntry & {
  folder: string;
  from: ConversationSource;
  running: boolean;
};

export function ToolCall({ message, result, folder, from, running }: Props) {
  const { t } = useTranslation();
  const answered = Object.keys(result?.answers ?? {}).length > 0;

  if (message.questions.length > 0)
    return (
      <div className="border-l-2 border-primary pl-3">
        {message.questions.map(({ question, options }) => (
          <div key={question} className="mb-2 break-words">
            <p
              className={cn(
                answered ? "text-sm text-muted-foreground" : "font-semibold",
              )}
            >
              {question}
            </p>
            {answered ? (
              <p className="font-semibold">
                {result?.answers[question] ??
                  t("conversation.questions.noAnswer")}
              </p>
            ) : (
              <ol className="list-decimal pl-6">
                {options.map((option) => (
                  <li key={option}>{option}</li>
                ))}
              </ol>
            )}
          </div>
        ))}
        {result && !answered && (
          <p className="text-sm break-words text-muted-foreground">
            {result.text}
          </p>
        )}
      </div>
    );

  if (message.todos.length > 0 && !result?.error)
    return (
      <ul className="grid gap-1 text-sm">
        {message.todos.map(({ content, status }, index) => {
          const { mark, label } =
            todoMarks[status as keyof typeof todoMarks] ?? todoMarks.pending;
          return (
            <li
              key={index}
              className={cn(
                "flex gap-2",
                label === "done" && "text-muted-foreground line-through",
                label === "inProgress" && "font-semibold",
              )}
            >
              <span aria-hidden>{mark}</span>
              <span className="sr-only">{t(`conversation.${label}`)}</span>
              <span className="min-w-0 break-words">{content}</span>
            </li>
          );
        })}
      </ul>
    );

  const view = toolView(message, result, folder);
  return (
    <details className="group min-w-0 text-sm">
      <summary className="cursor-pointer list-none [&::-webkit-details-marker]:hidden">
        <span className="flex min-h-11 items-center gap-2 md:min-h-8">
          <span
            aria-hidden
            className={cn(
              "size-2 shrink-0 rounded-full",
              running
                ? "bg-primary motion-safe:animate-pulse"
                : result?.error
                  ? "bg-destructive"
                  : result
                    ? "bg-running"
                    : "border border-muted-foreground",
            )}
          />
          <span className="max-w-[45%] shrink-0 truncate font-semibold">
            {view.name}
          </span>
          <span className="min-w-0 flex-1 truncate text-muted-foreground">
            {view.target}
          </span>
          {running ? (
            <span className="text-primary">
              <Elapsed since={message.at} />
            </span>
          ) : result?.error ? (
            <span className="shrink-0 font-semibold text-destructive">
              {t("conversation.toolFailed")}
            </span>
          ) : (
            !result && (
              <span className="shrink-0 text-muted-foreground">
                {t("conversation.toolPending")}
              </span>
            )
          )}
        </span>
        <Preview
          view={view}
          countOnly={message.tool === "Read"}
          cut={message.cut || Boolean(result?.cut)}
        />
      </summary>
      <div className="ml-4 grid gap-2 pb-2">
        {view.command && (
          <CopyPanel text={view.command} cut={message.cut} tone="terminal">
            <pre className={terminal}>
              <span aria-hidden className="text-terminal-accent select-none">
                ${" "}
              </span>
              {view.command}
              <Cut of={message} from={from} />
            </pre>
          </CopyPanel>
        )}
        {view.diff.length > 0 && (
          <div className={cn(panel, "px-0 pr-0")}>
            <DiffLines lines={view.diff} />
          </div>
        )}
        {view.text && (
          <CopyPanel text={view.text} cut={message.cut} tone="muted">
            <div className={panel}>{view.text}</div>
          </CopyPanel>
        )}
        {view.fields.length > 0 && (
          <dl className="grid gap-1 text-xs">
            {view.fields.map(({ name, value }) => (
              <div key={name} className="flex min-w-0 gap-2">
                <dt className="shrink-0 text-muted-foreground">{name}</dt>
                <dd className="max-h-96 min-w-0 overflow-auto font-mono break-words whitespace-pre-wrap">
                  {value}
                </dd>
              </div>
            ))}
          </dl>
        )}
        {!view.command && !(view.diff.length > 0 && result?.patch.length) && (
          <Cut of={message} from={from} />
        )}
        {result && (view.output || result.cut) && (
          <CopyPanel
            text={view.output}
            cut={result.cut}
            tone={view.command ? "terminal" : "muted"}
          >
            <pre
              className={view.command ? terminal : panel}
              aria-label={t("conversation.result")}
            >
              {view.output}
              <Cut of={result} from={from} />
            </pre>
          </CopyPanel>
        )}
      </div>
    </details>
  );
}

function Preview({
  view,
  countOnly,
  cut,
}: {
  view: ToolView;
  countOnly: boolean;
  cut: boolean;
}) {
  const { t } = useTranslation();
  const { lines, more } = firstLines(view.output, outputPreview);
  const hidden = Math.max(view.diff.length - diffPreview, 0);
  if (lines.length === 0 && view.diff.length === 0) return null;
  if (countOnly && cut) return null;
  return (
    <span
      aria-hidden
      className="ml-1 block border-l pl-3 font-mono text-xs text-muted-foreground group-open:hidden"
    >
      {countOnly && lines.length > 0 ? (
        t("conversation.lines", { count: textLines(view.output).length })
      ) : (
        <>
          {view.diff.length > 0 && (
            <span className="block text-foreground">
              <DiffLines lines={view.diff.slice(0, diffPreview)} />
            </span>
          )}
          {lines.map((line, index) => (
            <span key={index} className="block truncate whitespace-pre">
              {line || " "}
            </span>
          ))}
          {more + hidden > 0 && (
            <span className="block">
              {cut
                ? "…"
                : t("conversation.moreLines", { count: more + hidden })}
            </span>
          )}
        </>
      )}
    </span>
  );
}
