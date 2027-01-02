import { useMutation } from "@tanstack/react-query";
import { useEffect } from "react";
import { sessionsApi } from "@/lib/api";
import type { Message } from "@/lib/message-schema";
import type { Session } from "@/lib/session-schema";

const offeredAgainAfter = 5_000;
const canLeave = ["Bash", "PowerShell", "Agent", "Task"];

export function useBackground(
  machine: string,
  session: Session | undefined,
  call: Message | undefined,
) {
  const send = useMutation({
    mutationFn: (input: { call: string; since: Date }) =>
      sessionsApi.toBackground({
        machine,
        session: session?.id ?? "",
        since: input.since,
      }),
  });
  // The key was typed: Claude Code can still leave it aside.
  const { isSuccess, reset } = send;
  useEffect(() => {
    if (!isSuccess) return;
    const timer = setTimeout(reset, offeredAgainAfter);
    return () => clearTimeout(timer);
  }, [isSuccess, reset]);
  const mine = call !== undefined && send.variables?.call === call.id;

  return {
    offered:
      session?.status === "busy" &&
      Boolean(session.terminalId) &&
      canLeave.includes(call?.tool ?? ""),
    isSending: mine && (send.isPending || send.isSuccess),
    failed: mine && send.isError,
    press() {
      if (session && call)
        send.mutate({ call: call.id, since: session.statusSince });
    },
  };
}
