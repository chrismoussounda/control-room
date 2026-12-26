import { ChevronRight } from "lucide-react";
import { useTranslation } from "react-i18next";
import type { ConversationEntry } from "@/lib/conversation";
import type { Message } from "@/lib/message-schema";

const output =
  "max-h-96 overflow-auto bg-muted p-3 font-mono text-xs break-words whitespace-pre-wrap";

export function ToolCall({ message, result }: ConversationEntry) {
  const { t } = useTranslation();

  if (message.questions.length > 0)
    return (
      <div className="border-l-2 border-primary pl-3">
        {message.questions.map(({ question, options }) => (
          <div key={question} className="mb-2">
            <p className="font-semibold">{question}</p>
            <ol className="list-decimal pl-6">
              {options.map((option) => (
                <li key={option}>{option}</li>
              ))}
            </ol>
          </div>
        ))}
        {result && (
          <p className="text-sm break-words text-muted-foreground">
            {result.text}
          </p>
        )}
      </div>
    );

  return (
    <details className="group min-w-0 text-sm">
      <summary className="flex min-h-11 cursor-pointer items-center gap-2 text-muted-foreground md:min-h-8">
        <ChevronRight
          aria-hidden
          className="size-4 shrink-0 group-open:rotate-90"
        />
        <span className="shrink-0 font-semibold">{message.tool}</span>
        <span className="min-w-0 truncate font-mono text-xs">
          {message.summary}
        </span>
        {result?.error && (
          <span className="ml-auto shrink-0 font-semibold text-destructive">
            {t("conversation.toolFailed")}
          </span>
        )}
        {!result && (
          <span className="ml-auto shrink-0">
            {t("conversation.toolPending")}
          </span>
        )}
      </summary>
      <div className="grid gap-2 pb-2">
        <pre className={output}>
          {message.text}
          <Cut of={message} />
        </pre>
        {result && (result.text || result.images > 0) && (
          <pre className={output} aria-label={t("conversation.result")}>
            {result.text}
            <Cut of={result} />
            <Images of={result} />
          </pre>
        )}
      </div>
    </details>
  );
}

export function Cut({ of }: { of: Message }) {
  const { t } = useTranslation();
  if (!of.cut) return null;
  return (
    <span className="block font-sans text-sm text-muted-foreground italic">
      {t("conversation.cut")}
    </span>
  );
}

export function Images({ of }: { of: Message }) {
  const { t } = useTranslation();
  if (of.images === 0) return null;
  return (
    <span className="block font-sans text-sm text-muted-foreground italic">
      {t("conversation.images", { count: of.images })}
    </span>
  );
}
