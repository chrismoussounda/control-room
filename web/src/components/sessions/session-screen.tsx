import { Link } from "@tanstack/react-router";
import { ArrowDown } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useAside } from "@/hooks/use-aside";
import { useAsked } from "@/hooks/use-asked";
import { useOpenDialog } from "@/hooks/use-open-dialog";
import { usePastTitle, useSession } from "@/hooks/use-session";
import { useSessionMessages } from "@/hooks/use-session-messages";
import { useSentMessages } from "@/hooks/use-sent-messages";
import { useSharedWork } from "@/hooks/use-shared-work";
import { useStatusLabel } from "@/hooks/use-status-label";
import { useStickToBottom } from "@/hooks/use-stick-to-bottom";
import { useTakeOver } from "@/hooks/use-take-over";
import { useWaitingLabel } from "@/hooks/use-waiting-label";
import { cn } from "@/lib/utils";
import { answerableQuestion, requestIsUnseen, workUnderWay } from "@/lib/turn";
import { AsidePanel } from "./aside-panel";
import { MessageList } from "./message-list";
import { OpenDialog } from "./open-dialog";
import { PageHead } from "@/components/layout/page-head";
import { QuestionForm } from "./question-form";
import { ReplyBar } from "./reply-bar";
import { SentMessages } from "./sent-messages";
import { SharedWork } from "./shared-work";
import { WorkLine } from "./work-line";

const control =
  "inline-flex min-h-11 items-center text-sm underline underline-offset-4";

export function SessionScreen({
  machineId,
  id,
}: {
  machineId: string;
  id: string;
}) {
  const { t } = useTranslation();
  const statusLabel = useStatusLabel();
  const waitingLabel = useWaitingLabel();
  const pastTitle = usePastTitle();
  const sharedWork = useSharedWork();
  const { session, ended, offline } = useSession(machineId, id);
  const messages = useSessionMessages(machineId, id);
  const { dialog, ...answering } = useOpenDialog(machineId, session);
  const form = useAsked(machineId, session);
  const { asked } = form;
  const aside = useAside(machineId, id);
  const work = workUnderWay(session, messages.conversation, messages.entries);
  const sent = useSentMessages(
    machineId,
    id,
    session,
    messages.conversation?.messages,
  );
  const { atBottom, toBottom, barRef } = useStickToBottom(
    messages.entries[0]?.message.id,
    messages.conversation?.to,
    messages.entries,
    `${Boolean(work) || session?.status} ${session?.terminalId} ${sent.length} ${Boolean(dialog)} ${asked?.id}`,
  );
  const takeOver = useTakeOver(machineId, id, session);
  const waiting = session?.status === "waiting";
  const unseenRequest =
    waiting && requestIsUnseen(messages.conversation, messages.entries);
  const terminalId = session?.terminalId ?? takeOver.startingIn;
  const hasReplyBar = Boolean(
    session?.status &&
    (session.terminalId || (!waiting && !takeOver.startingIn)) &&
    !dialog &&
    !asked,
  );

  return (
    <section className="flex flex-1 flex-col [overflow-anchor:none]">
      <PageHead
        oneLine
        title={session?.name || pastTitle || t("conversation.one")}
        note={
          <p
            role="status"
            className={cn(
              "truncate text-sm",
              waiting ? "font-semibold text-primary" : "text-muted-foreground",
            )}
          >
            {takeOver.startingIn
              ? t(
                  takeOver.resuming
                    ? "conversation.resuming"
                    : "conversation.takingOver",
                )
              : session
                ? statusLabel(session.status)
                : offline
                  ? t("conversation.offline")
                  : ended && t("conversation.ended")}
          </p>
        }
      >
        {terminalId && (
          <Link
            to="/machines/$machineId/terminals/$id"
            params={{ machineId, id: terminalId }}
            className={cn(control, "font-semibold")}
          >
            {t(waiting ? "sessions.answer" : "conversation.terminal")}
          </Link>
        )}
        {session && !terminalId && !messages.unwritten && (
          <button
            type="button"
            className={cn(
              control,
              "font-semibold",
              takeOver.armed && "text-destructive",
            )}
            disabled={takeOver.isPending}
            onClick={takeOver.press}
          >
            {t(
              takeOver.armed
                ? "conversation.confirmTakeOver"
                : takeOver.isPending
                  ? "conversation.takingOver"
                  : "conversation.takeOver",
            )}
          </button>
        )}
        {session && (
          <SharedWork
            notes={sharedWork(machineId, session)}
            className="basis-full pb-2 group-data-back/head:pl-3"
          />
        )}
        {(takeOver.armed || takeOver.failure) && (
          <p
            role="alert"
            className="basis-full pb-2 text-sm text-destructive group-data-back/head:pl-3"
          >
            {t(
              takeOver.failure && !takeOver.armed
                ? `conversation.takeOverFailure.${takeOver.failure}`
                : waiting
                  ? "conversation.cutsQuestion"
                  : "conversation.cutsWork",
            )}
          </p>
        )}
      </PageHead>

      {messages.hasOlder && (
        <Button
          variant="outline"
          className="mt-4 h-11 self-center px-4 text-base"
          disabled={messages.loadingOlder}
          onClick={messages.loadOlder}
        >
          {t("conversation.older")}
        </Button>
      )}
      {messages.olderFailed && (
        <p role="alert" className="pt-2 text-center text-sm text-destructive">
          {t("conversation.olderFailed")}
        </p>
      )}
      {messages.isPending && (
        <div
          role="status"
          aria-label={t("conversation.loading")}
          className="pt-6"
        >
          <Skeleton className="h-12 w-full rounded-none" />
        </div>
      )}
      {messages.unwritten && sent.length === 0 ? (
        <p className="py-10 font-heading text-lg text-muted-foreground italic">
          {t("conversation.empty")}
        </p>
      ) : (
        <MessageList
          entries={
            asked
              ? messages.entries.filter(
                  ({ message, result }) =>
                    result || message.questions.length === 0,
                )
              : messages.entries
          }
          folder={session?.cwd ?? ""}
          from={messages.from}
          workingSince={work?.since}
          hasOlder={messages.hasOlder}
        />
      )}
      <SentMessages sent={sent} />
      {work && <WorkLine work={work} machineId={machineId} session={session} />}
      {messages.failed && !messages.unwritten && (
        <p role="alert" className="pb-4 text-sm text-destructive">
          {t("conversation.failed")}
        </p>
      )}
      {dialog && <OpenDialog dialog={dialog} {...answering} />}
      {asked && <QuestionForm key={asked.id} asked={asked} form={form} />}
      {!dialog &&
        !asked &&
        waiting &&
        (session.waitingFor || unseenRequest) && (
          <div className="mb-4 border-l-2 border-primary pl-3 break-words">
            {session.waitingFor && (
              <p className="font-semibold">
                {waitingLabel(session.waitingFor)}
              </p>
            )}
            {unseenRequest && (
              <p className="text-sm">
                {t(
                  session.terminalId
                    ? "conversation.unseenInTerminal"
                    : "conversation.unseen",
                )}
              </p>
            )}
          </div>
        )}
      <div
        ref={barRef}
        className={cn(
          "sticky bottom-0 z-10",
          (session?.terminalId || hasReplyBar) &&
            "-mx-4 mt-auto border-t border-rule bg-background px-4 @3xl/page:mx-0 @3xl/page:px-0",
        )}
      >
        {!atBottom && (
          <Button
            variant="outline"
            className="absolute bottom-full left-1/2 mb-4 h-11 -translate-x-1/2 px-4 text-base dark:bg-background"
            onClick={toBottom}
          >
            <ArrowDown aria-hidden />
            {t("conversation.newest")}
          </Button>
        )}
        {session && hasReplyBar && (
          <ReplyBar
            aside={aside}
            machineId={machineId}
            session={session}
            terminalId={session.terminalId}
            question={answerableQuestion(
              session,
              messages.conversation,
              messages.entries,
              messages.readDuring,
            )}
          />
        )}
      </div>
      {session && !hasReplyBar && (
        <button
          type="button"
          className="min-h-11 self-end text-sm text-muted-foreground underline underline-offset-4"
          onClick={aside.show}
        >
          {t("conversation.aside.open")}
        </button>
      )}
      <AsidePanel aside={aside} />
    </section>
  );
}
