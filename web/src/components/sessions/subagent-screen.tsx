import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { PageHead } from "@/components/layout/page-head";
import { useSubagentConversation } from "@/hooks/use-subagent-conversation";
import { EarlierMessages } from "./earlier-messages";
import { MessageList } from "./message-list";
import { NewestButton } from "./newest-button";
import { SentMessages } from "./sent-messages";
import { SubagentReply } from "./subagent-reply";
import { WorkLine } from "./work-line";

export function SubagentScreen({
  machineId,
  id,
}: {
  machineId: string;
  id: string;
}) {
  const { t } = useTranslation();
  const {
    place,
    session,
    title,
    state,
    messages,
    sent,
    work,
    atBottom,
    toBottom,
    barRef,
  } = useSubagentConversation(machineId, id);

  return (
    <section className="flex flex-1 flex-col [overflow-anchor:none]">
      <PageHead
        oneLine
        title={title || t("subagents.one")}
        note={
          <p role="status" className="truncate text-sm text-muted-foreground">
            {state && t(`subagents.state.${state}`)}
          </p>
        }
      >
        <Link
          to="/machines/$machineId/sessions/$id"
          params={{ machineId, id: place.session }}
          title={session?.name}
          className="inline-flex min-h-11 items-center text-sm font-semibold underline underline-offset-4"
        >
          {t("conversation.one")}
        </Link>
      </PageHead>
      <EarlierMessages messages={messages} />
      {messages.unwritten && sent.length === 0 ? (
        <p className="py-10 font-heading text-lg text-muted-foreground italic">
          {t("subagents.empty")}
        </p>
      ) : (
        <MessageList
          entries={messages.entries}
          folder={session?.cwd ?? ""}
          from={messages.from}
          workingSince={work?.since}
          hasOlder={messages.hasOlder}
        />
      )}
      <SentMessages sent={sent} />
      {work && (
        <WorkLine work={work} machineId={machineId} session={undefined} />
      )}
      {messages.failed && !messages.unwritten && (
        <p role="alert" className="pb-4 text-sm text-destructive">
          {t("conversation.failed")}
        </p>
      )}
      <div
        ref={barRef}
        className="sticky bottom-0 z-10 -mx-4 mt-auto border-t border-rule bg-background px-4 @3xl/page:mx-0 @3xl/page:px-0"
      >
        {!atBottom && <NewestButton onClick={toBottom} />}
        {session?.status && state && (
          <SubagentReply
            machineId={machineId}
            place={place}
            session={session}
            running={state === "running"}
          />
        )}
      </div>
    </section>
  );
}
