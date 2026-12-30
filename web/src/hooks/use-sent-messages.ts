import { useEffect, useMemo } from "react";
import type { Message } from "@/lib/message-schema";
import { unwritten, type SentMessage } from "@/lib/sent-messages";
import type { Session } from "@/lib/session-schema";
import { useSentStore } from "@/stores/sent-messages";

const none: SentMessage[] = [];

// Some of what is sent never shows as a message, such as a command that Claude Code runs itself.
const forgottenAfter = 10_000;

export function useSentMessages(
  machine: string,
  id: string,
  session: Session | undefined,
  messages: Message[] | undefined,
): SentMessage[] {
  const key = `${machine}/${id}`;
  const sent = useSentStore((state) => state.sent[key] ?? none);
  const change = useSentStore((state) => state.change);
  const shown = useMemo(
    () => unwritten(sent, messages ?? []),
    [sent, messages],
  );

  useEffect(() => {
    if (shown.length < sent.length) change(key, () => shown);
  }, [shown, sent, key, change]);

  // A message sent to a session at work, or that asks something, still waits for its turn.
  const atRest = session?.status === "idle";
  useEffect(() => {
    if (!atRest || !sent.some(({ accepted }) => accepted)) return;
    const timer = setTimeout(
      () => change(key, (held) => held.filter(({ accepted }) => !accepted)),
      forgottenAfter,
    );
    return () => clearTimeout(timer);
  }, [atRest, sent, key, change]);

  return shown;
}
