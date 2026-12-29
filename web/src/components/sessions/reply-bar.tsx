import { Link } from "@tanstack/react-router";
import { SendHorizontal, Square } from "lucide-react";
import { useTranslation } from "react-i18next";
import { QuickReplies } from "@/components/terminals/quick-replies";
import { Button } from "@/components/ui/button";
import { useInterrupt } from "@/hooks/use-interrupt";
import { usePhoneLayout } from "@/hooks/use-phone-layout";
import { useReply } from "@/hooks/use-reply";
import type { Session } from "@/lib/session-schema";

export function ReplyBar({
  machineId,
  session,
  terminalId,
  choicesShown,
}: {
  machineId: string;
  session: Session;
  terminalId: string;
  choicesShown: boolean;
}) {
  const { t } = useTranslation();
  const phone = usePhoneLayout();
  const reply = useReply(machineId, session);
  const interrupt = useInterrupt(machineId, session);
  const failure = reply.failure ?? interrupt.failure;
  const waiting = session.status === "waiting";

  return (
    <>
      {failure && (
        <p role="alert" className="pt-2 text-sm text-destructive">
          {t(`conversation.reply.failure.${failure}`)}
        </p>
      )}
      {waiting && choicesShown && (
        <QuickReplies
          key={session.statusSince.getTime()}
          press={reply.choose}
          disabled={false}
          className="grid touch-manipulation"
        />
      )}
      {waiting && !choicesShown && (
        <Link
          to="/machines/$machineId/terminals/$id"
          params={{ machineId, id: terminalId }}
          className="my-2 flex h-11 items-center justify-center bg-primary px-4 text-base font-semibold text-primary-foreground"
        >
          {t("conversation.reply.inTerminal")}
        </Link>
      )}
      {!waiting && (
        <form
          aria-label={t("conversation.reply.title")}
          className="flex items-end gap-2 py-2"
          onSubmit={(event) => {
            event.preventDefault();
            reply.send();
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
              // Safari ends the composition before the Enter that accepts a word: only 229 marks it.
              if (event.nativeEvent.isComposing || event.keyCode === 229)
                return;
              event.preventDefault();
              reply.send();
            }}
          />
          {interrupt.offered && (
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
          <Button
            type="submit"
            className="size-11"
            aria-label={t(
              reply.isSending
                ? "conversation.reply.sending"
                : "conversation.reply.send",
            )}
            disabled={!reply.canSend}
          >
            <SendHorizontal aria-hidden />
          </Button>
        </form>
      )}
      {reply.queued && (
        <p role="status" className="pb-2 text-sm text-muted-foreground">
          {t("conversation.reply.queued")}
        </p>
      )}
    </>
  );
}
