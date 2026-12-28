import { Link } from "@tanstack/react-router";
import { ArrowDown } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useSession } from "@/hooks/use-session";
import { useSessionMessages } from "@/hooks/use-session-messages";
import { useStatusLabel } from "@/hooks/use-status-label";
import { useStickToBottom } from "@/hooks/use-stick-to-bottom";
import { useTakeOver } from "@/hooks/use-take-over";
import { cn } from "@/lib/utils";
import { requestIsUnseen, workUnderWay } from "@/lib/turn";
import { MessageList } from "./message-list";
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
  const { session, ended } = useSession(machineId, id);
  const messages = useSessionMessages(machineId, id);
  const work = workUnderWay(session, messages.conversation, messages.entries);
  const { atBottom, toBottom } = useStickToBottom(
    messages.entries[0]?.message.id,
    messages.conversation?.to,
    messages.entries,
    Boolean(work) || session?.status,
  );
  const takeOver = useTakeOver(machineId, id, session?.status);
  const waiting = session?.status === "waiting";
  const unseenRequest =
    waiting && requestIsUnseen(messages.conversation, messages.entries);

  return (
    <section className="flex flex-1 flex-col [overflow-anchor:none]">
      <div className="sticky top-0 z-10 -mx-4 flex flex-wrap items-baseline gap-x-4 border-b border-rule bg-background px-4 md:mx-0 md:px-0">
        <Link to="/" className={cn(control, "text-muted-foreground")}>
          {t("terminals.back")}
        </Link>
        <h1 className="order-last min-w-0 basis-full truncate pb-2 font-heading text-lg font-semibold md:order-none md:flex-1 md:basis-0 md:pb-0">
          {session?.name || t("conversation.one")}
        </h1>
        <p
          role="status"
          className={cn(
            "ml-auto text-sm md:ml-0",
            waiting ? "font-semibold text-primary" : "text-muted-foreground",
          )}
        >
          {session
            ? statusLabel(session.status)
            : ended && t("conversation.ended")}
        </p>
        {session?.terminalId && (
          <Link
            to="/machines/$machineId/terminals/$id"
            params={{ machineId, id: session.terminalId }}
            className={cn(control, "font-semibold")}
          >
            {t(waiting ? "sessions.answer" : "conversation.terminal")}
          </Link>
        )}
        {session && !session.terminalId && !messages.unwritten && (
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
        {(takeOver.armed || takeOver.failure) && (
          <p role="alert" className="basis-full pb-2 text-sm text-destructive">
            {t(
              takeOver.failure && !takeOver.armed
                ? `conversation.takeOverFailure.${takeOver.failure}`
                : waiting
                  ? "conversation.cutsQuestion"
                  : "conversation.cutsWork",
            )}
          </p>
        )}
      </div>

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
      {messages.unwritten ? (
        <p className="py-10 font-heading text-lg text-muted-foreground italic">
          {t("conversation.empty")}
        </p>
      ) : (
        <MessageList
          entries={messages.entries}
          folder={session?.cwd ?? ""}
          from={messages.from}
          workingSince={work?.since}
        />
      )}
      {work && <WorkLine work={work} folder={session?.cwd ?? ""} />}
      {messages.failed && !messages.unwritten && (
        <p role="alert" className="pb-4 text-sm text-destructive">
          {t("conversation.failed")}
        </p>
      )}
      {waiting && (session.waitingFor || unseenRequest) && (
        <div className="mb-4 border-l-2 border-primary pl-3 break-words">
          <p className="font-semibold">{session.waitingFor}</p>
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
      {!atBottom && (
        <Button
          variant="outline"
          className="sticky bottom-4 h-11 self-center px-4 text-base dark:bg-background"
          onClick={toBottom}
        >
          <ArrowDown aria-hidden />
          {t("conversation.newest")}
        </Button>
      )}
    </section>
  );
}
