import { ChevronRight } from "lucide-react";
import { memo } from "react";
import { useTranslation } from "react-i18next";
import { CopyPanel } from "@/components/layout/copy-button";
import type { ConversationSource } from "@/lib/api";
import type { ConversationEntry } from "@/lib/conversation";
import { useDurationLabel } from "@/hooks/use-duration-label";
import { OpenPicture, usePictureViewer } from "@/hooks/use-picture-viewer";
import { clockTime } from "@/lib/format";
import { picturesOf } from "@/lib/pictures";
import { MessageMarkdown } from "./message-markdown";
import { Cut } from "./message-notes";
import { PictureViewer } from "./picture-viewer";
import { Pictures } from "./pictures";
import { terminal } from "./styles";
import { ToolCall } from "./tool-call";

type Place = {
  // The session's folder: paths inside it are shown from there.
  folder: string;
  from: ConversationSource;
};

export function MessageList({
  entries,
  folder,
  from,
  workingSince,
  hasOlder,
}: Place & {
  entries: ConversationEntry[];
  workingSince?: Date;
  hasOlder: boolean;
}) {
  const { t } = useTranslation();
  const pictures = picturesOf(entries);
  const viewer = usePictureViewer(pictures);
  return (
    <OpenPicture value={viewer.open}>
      <ol aria-label={t("conversation.title")} className="grid gap-3 py-4">
        {entries.map(({ message, result }) => (
          <li key={message.id} className="min-w-0">
            <Entry
              message={message}
              result={result}
              folder={folder}
              from={from}
              running={
                !result &&
                workingSince !== undefined &&
                message.at >= workingSince
              }
            />
          </li>
        ))}
      </ol>
      <PictureViewer
        viewer={viewer}
        total={pictures.length}
        hasOlder={hasOlder}
        from={from}
      />
    </OpenPicture>
  );
}

const Entry = memo(function Entry({
  message,
  result,
  folder,
  from,
  running,
}: ConversationEntry & Place & { running: boolean }) {
  const { t, i18n } = useTranslation();
  const durationLabel = useDurationLabel();

  switch (message.kind) {
    case "user":
      return (
        <div className="ml-6 bg-secondary px-3 py-2 md:ml-24">
          <p className="mb-1 text-xs text-muted-foreground">
            {t("conversation.you")} · {clockTime(message.at, i18n.language)}
          </p>
          <div className="flex gap-3">
            <div className="min-w-0 flex-1 break-words whitespace-pre-wrap">
              {message.text}
              <Cut of={message} from={from} />
            </div>
            <Pictures of={message} from={from} />
          </div>
        </div>
      );
    case "assistant":
      return (
        <div>
          <span className="sr-only">Claude</span>
          <MessageMarkdown text={message.text} />
          <Cut of={message} from={from} />
        </div>
      );
    case "tool":
      return (
        <div className="flex gap-3">
          <div className="min-w-0 flex-1">
            <ToolCall
              message={message}
              result={result}
              folder={folder}
              from={from}
              running={running}
            />
          </div>
          {result && <Pictures of={result} from={from} />}
        </div>
      );
    case "output":
      return (
        <CopyPanel text={message.text} cut={message.cut} tone="terminal">
          <pre className={terminal} aria-label={t("conversation.output")}>
            {message.text}
            <Cut of={message} from={from} />
          </pre>
        </CopyPanel>
      );
    case "turnEnd":
      return (
        <p className="text-sm text-muted-foreground">
          <span aria-hidden>✻ </span>
          {t("conversation.turnEnd", {
            duration: durationLabel(message.durationMs),
          })}
        </p>
      );
    case "interrupted":
      return (
        <p className="text-sm font-semibold text-destructive">
          {t("conversation.interrupted")}
        </p>
      );
    case "task":
      return (
        <p className="text-sm break-words text-muted-foreground italic">
          {message.text || t("conversation.task")}
        </p>
      );
    case "peer":
      return (
        <details className="group min-w-0 text-sm text-muted-foreground">
          <summary className="flex min-h-11 cursor-pointer items-center gap-2 italic md:min-h-8">
            <ChevronRight
              aria-hidden
              className="size-4 shrink-0 group-open:rotate-90"
            />
            {t("conversation.peer")}
          </summary>
          <div className="border-l-2 pl-3 break-words whitespace-pre-wrap">
            {message.text}
            <Cut of={message} from={from} />
          </div>
        </details>
      );
    case "compaction":
      return (
        <p className="border-b text-center text-sm text-muted-foreground italic">
          {t("conversation.compaction")}
        </p>
      );
    default:
      return null;
  }
});
