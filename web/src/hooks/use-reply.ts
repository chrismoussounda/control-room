import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { ApiError, sessionsApi, type QuickChoice } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import type { Session } from "@/lib/session-schema";
import { useDraftStore } from "@/stores/drafts";

export type ReplyFailure =
  "typed" | "changed" | "closed" | "long" | "offline" | "stuck" | "agent";

export function failureOf(error: Error | null): ReplyFailure | undefined {
  if (!error) return undefined;
  const status = error instanceof ApiError ? error.status : undefined;
  if (status === 409) return "changed";
  if (status === 404) return "closed";
  if (status === 413) return "long";
  if (status === 503) return "offline";
  if (status === 504) return "stuck";
  return "agent";
}

export function useReply(machine: string, session: Session) {
  const queryClient = useQueryClient();
  const key = `${machine}/${session.id}`;
  const draft = useDraftStore((state) => state.drafts[key] ?? "");
  const writeDraft = useDraftStore((state) => state.write);
  const [queued, setQueued] = useState(false);

  const say = useMutation({
    mutationFn: (input: { text: string; atWork: boolean }) =>
      sessionsApi.say({ machine, session: session.id, text: input.text }),
    onSuccess: ({ entered }, { atWork }) => {
      setQueued(entered && atWork);
      void queryClient.invalidateQueries({
        queryKey: queryKeys.messages(machine, session.id),
      });
    },
    onError: (_, { text }) =>
      writeDraft(key, (since) => (since ? `${text}\n${since}` : text)),
  });
  const choose = useMutation({
    mutationFn: (input: { choice: QuickChoice; since: Date }) =>
      sessionsApi.choose({ machine, session: session.id, ...input }),
  });

  const canSend = draft.trim() !== "" && !say.isPending;
  const anotherQuestion =
    session.status === "waiting" &&
    choose.variables?.since.getTime() !== session.statusSince.getTime();

  return {
    draft,
    write(text: string) {
      writeDraft(key, () => text);
      setQueued(false);
      choose.reset();
      if (!say.isPending) say.reset();
    },
    send() {
      if (!canSend) return;
      choose.reset();
      writeDraft(key, () => "");
      say.mutate({ text: draft, atWork: session.status === "busy" });
    },
    canSend,
    isSending: say.isPending,
    queued: queued && session.status === "busy",
    failure:
      say.data?.entered === false
        ? "typed"
        : (failureOf(say.error) ??
          (anotherQuestion ? undefined : failureOf(choose.error))),
    choose(choice: QuickChoice) {
      say.reset();
      choose.mutate({ choice, since: session.statusSince });
    },
  };
}
