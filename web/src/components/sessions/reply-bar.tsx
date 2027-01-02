import { Link } from "@tanstack/react-router";
import { Square } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { QuickReplies } from "@/components/terminals/quick-replies";
import { Button } from "@/components/ui/button";
import type { useAside } from "@/hooks/use-aside";
import { useInterrupt } from "@/hooks/use-interrupt";
import { usePhoneLayout } from "@/hooks/use-phone-layout";
import { useReply } from "@/hooks/use-reply";
import { asideTyped } from "@/lib/aside-schema";
import type { Question } from "@/lib/message-schema";
import type { Session } from "@/lib/session-schema";
import { CommandMenu } from "./command-menu";
import { FreeAnswer } from "./free-answer";
import { ModeButton } from "./mode-button";
import { UsageRing } from "./usage-ring";
import { SendButton } from "./send-button";

export function ReplyBar({
  machineId,
  session,
  terminalId,
  question,
  aside,
}: {
  machineId: string;
  session: Session;
  terminalId: string | undefined;
  question: Question | undefined;
  aside: ReturnType<typeof useAside>;
}) {
  const { t } = useTranslation();
  const phone = usePhoneLayout();
  const reply = useReply(machineId, session);
  const interrupt = useInterrupt(machineId, session);
  const send = (options?: { now: boolean }) => {
    const question = asideTyped(reply.draft);
    if (question === undefined) return reply.send(options);
    if (aside.ask(question)) reply.write("");
  };
  const failure = reply.failure ?? interrupt.failure;
  const waiting = session.status === "waiting";
  const asked = session.statusSince.getTime();
  const [writingFor, setWritingFor] = useState<number>();
  const writing = question !== undefined && writingFor === asked;

  return (
    <>
      {failure && (
        <p role="alert" className="pt-2 text-sm text-destructive">
          {t(`conversation.reply.failure.${failure}`)}
        </p>
      )}
      {waiting && question && !writing && (
        <QuickReplies
          key={asked}
          press={reply.choose}
          disabled={false}
          className="grid touch-manipulation"
          options={question.options.length}
          writeOwn={
            question.multiSelect ? undefined : () => setWritingFor(asked)
          }
        />
      )}
      {waiting && writing && (
        <FreeAnswer
          key={asked}
          send={(text) => reply.answer(text, question.options.length + 1)}
          cancel={() => setWritingFor(undefined)}
          isSending={reply.isAnswering}
        />
      )}
      {waiting && !question && terminalId && (
        <Link
          to="/machines/$machineId/terminals/$id"
          params={{ machineId, id: terminalId }}
          className="my-2 flex h-11 items-center justify-center bg-primary px-4 text-base font-semibold text-primary-foreground"
        >
          {t("conversation.reply.inTerminal")}
        </Link>
      )}
      {!waiting && terminalId && (
        <CommandMenu
          machineId={machineId}
          sessionId={session.id}
          draft={reply.draft}
          pick={reply.write}
        />
      )}
      {!waiting && (
        <form
          aria-label={t("conversation.reply.title")}
          className="flex items-end gap-2 py-2"
          onSubmit={(event) => {
            event.preventDefault();
            send();
          }}
        >
          <textarea
            aria-label={t("conversation.reply.message")}
            placeholder={t("conversation.reply.message")}
            className="field-sizing-content max-h-40 min-h-11 min-w-0 flex-1 resize-none border bg-background p-2 text-base"
            rows={1}
            value={reply.draft}
            onChange={(event) => reply.write(event.target.value)}
            onKeyDown={(event) => {
              // A phone's keyboard has no Shift+Enter: there, Enter is a new line.
              if (phone || event.key !== "Enter" || event.shiftKey) return;
              const now = event.ctrlKey || event.metaKey;
              // Safari ends the composition before the Enter that accepts a word: only 229 marks it.
              if (event.nativeEvent.isComposing || event.keyCode === 229)
                return;
              event.preventDefault();
              if (terminalId && now && reply.queued && !reply.canSend)
                reply.sendNow();
              else send({ now: now && terminalId !== undefined });
            }}
          />
          {terminalId && interrupt.offered && (
            <Button
              type="button"
              variant="outline"
              className="size-11"
              aria-label={t("conversation.reply.interrupt")}
              disabled={interrupt.held}
              onClick={interrupt.press}
            >
              <Square aria-hidden />
            </Button>
          )}
          <SendButton isSending={reply.isSending} canSend={reply.canSend} />
        </form>
      )}
      {!waiting && (
        <div className="flex flex-wrap items-center justify-between gap-x-4">
          {terminalId ? (
            <ModeButton machineId={machineId} sessionId={session.id} />
          ) : (
            <p className="min-w-0 flex-1 text-sm text-muted-foreground">
              {t("conversation.reply.notAYes")}
            </p>
          )}
          <UsageRing machineId={machineId} sessionId={session.id} />
          <button
            type="button"
            className="min-h-11 text-sm text-muted-foreground underline underline-offset-4"
            onClick={aside.show}
          >
            {t("conversation.aside.open")}
          </button>
        </div>
      )}
      {reply.queued && (
        <div className="flex items-center justify-between gap-3 pb-2 text-sm">
          <p role="status" className="text-muted-foreground">
            {t("conversation.reply.queued")}
          </p>
          {terminalId && (
            <button
              type="button"
              className="min-h-11 shrink-0 font-semibold underline underline-offset-4 disabled:opacity-50"
              disabled={reply.isHurrying}
              onClick={reply.sendNow}
            >
              {t("conversation.reply.now")}
            </button>
          )}
        </div>
      )}
    </>
  );
}
