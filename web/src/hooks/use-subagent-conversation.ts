import { useMemo } from "react";
import { subagentAddress, subagentPlace } from "@/lib/subagent-place";
import { turnWork } from "@/lib/turn";
import { useSentMessages } from "./use-sent-messages";
import { usePastTitle, useSession } from "./use-session";
import { useSessionMessages } from "./use-session-messages";
import { useStickToBottom } from "./use-stick-to-bottom";
import { useSubagents } from "./use-subagents";

export function useSubagentConversation(machineId: string, id: string) {
  const place = subagentPlace(id);
  const pastTitle = usePastTitle();
  const { session } = useSession(machineId, place.session);
  const { subagents } = useSubagents(machineId, place.session, session);
  const report = subagents.find(({ id }) => id === place.subagent);
  const messages = useSessionMessages(machineId, place.session, place.subagent);
  // What the session passes on is written as a message of its own.
  const received = useMemo(
    () =>
      messages.conversation?.messages.map((message) =>
        message.kind === "peer" ? { ...message, kind: "user" } : message,
      ),
    [messages.conversation],
  );
  const sent = useSentMessages(
    machineId,
    subagentAddress(place),
    session,
    received,
  );
  const work =
    report?.state === "running"
      ? turnWork(messages.conversation, messages.entries, report.startedAt)
      : undefined;
  const { atBottom, toBottom, barRef } = useStickToBottom(
    messages.entries[0]?.message.id,
    messages.conversation?.to,
    messages.entries,
    `${report?.state} ${session?.status} ${sent.length}`,
  );
  return {
    place,
    session,
    title: report?.description || pastTitle,
    state: report?.state,
    messages,
    sent,
    work,
    atBottom,
    toBottom,
    barRef,
  };
}
