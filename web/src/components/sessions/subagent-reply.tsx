import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { useSubagentReply } from "@/hooks/use-subagent-reply";
import type { Session } from "@/lib/session-schema";
import type { SubagentPlace } from "@/lib/subagent-place";
import { ReplyField } from "./reply-field";

export function SubagentReply({
  machineId,
  place,
  session,
  running,
}: {
  machineId: string;
  place: SubagentPlace;
  session: Session;
  running: boolean;
}) {
  const { t } = useTranslation();
  const reply = useSubagentReply(machineId, place, session);
  const direct = running && session.terminalId !== undefined;

  if (session.status === "waiting")
    return (
      <Link
        to="/machines/$machineId/sessions/$id"
        params={{ machineId, id: session.id }}
        className="my-2 flex min-h-11 items-center justify-center bg-primary px-4 py-2 text-center text-base font-semibold text-primary-foreground"
      >
        {t("subagents.waiting")}
      </Link>
    );
  return (
    <>
      {reply.failure && (
        <p role="alert" className="pt-2 text-sm text-destructive">
          {reply.failure === "changed" || reply.failure === "typed"
            ? t(`subagents.failure.${reply.failure}`)
            : t(`conversation.reply.failure.${reply.failure}`)}
        </p>
      )}
      <ReplyField
        title={t("conversation.reply.title")}
        label={t("subagents.message")}
        draft={reply.draft}
        write={reply.write}
        send={reply.send}
        isSending={reply.isSending}
        canSend={reply.canSend}
      />
      {!direct && (
        <p className="pb-2 text-sm text-muted-foreground">
          {t("subagents.through")}
        </p>
      )}
    </>
  );
}
