import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { ApiError, sessionsApi, type QuickChoice } from "@/lib/api";
import { isCommand } from "@/lib/command-search";
import { queryKeys } from "@/lib/query-keys";
import type { Session } from "@/lib/session-schema";
import { useDraftStore } from "@/stores/drafts";
import { useSentStore } from "@/stores/sent-messages";
import type { Held } from "./use-session-messages";

const answerLimit = 5_000;

export type ReplyFailure =
  | "typed"
  | "unseen"
  | "command"
  | "changed"
  | "closed"
  | "unreachable"
  | "long"
  | "offline"
  | "stuck"
  | "agent";

export function failureOf(error: Error | null): ReplyFailure | undefined {
  if (!error) return undefined;
  const status = error instanceof ApiError ? error.status : undefined;
  if (status === 409) return "changed";
  if (status === 404) return "closed";
  if (status === 413) return "long";
  if (status === 422) return "unreachable";
  if (status === 503) return "offline";
  if (status === 504) return "stuck";
  return "agent";
}

export function useReply(machine: string, session: Session) {
  const queryClient = useQueryClient();
  const key = `${machine}/${session.id}`;
  const draft = useDraftStore((state) => state.drafts[key] ?? "");
  const writeDraft = useDraftStore((state) => state.write);
  const changeSent = useSentStore((state) => state.change);
  const [queued, setQueued] = useState(false);
  const [refused, setRefused] = useState(false);

  const hurry = useMutation({
    mutationFn: (since: Date) =>
      sessionsApi.sendNow({ machine, session: session.id, since }),
    // Refused means that the work has ended: the messages have gone out by themselves.
    onSettled: (_, error) => {
      if (!error || failureOf(error) === "changed") setQueued(false);
    },
  });
  const say = useMutation({
    mutationFn: (input: {
      id: number;
      text: string;
      atWork: boolean;
      now: boolean;
    }) => sessionsApi.say({ machine, session: session.id, text: input.text }),
    onMutate: ({ id, text }) => {
      const held = queryClient.getQueryData<Held>(
        queryKeys.messages(machine, session.id),
      );
      changeSent(key, (sent) => [
        ...sent,
        {
          id,
          text,
          sentAt: Date.now(),
          after: held?.conversation?.messages.at(-1)?.id,
          accepted: false,
        },
      ]);
    },
    onSuccess: ({ entered }, { id, atWork, now }) => {
      changeSent(key, (sent) =>
        entered
          ? sent.map((one) =>
              one.id === id ? { ...one, accepted: true } : one,
            )
          : sent.filter((one) => one.id !== id),
      );
      setQueued(entered && atWork);
      if (entered && atWork && now) hurry.mutate(session.statusSince);
      void queryClient.invalidateQueries({
        queryKey: queryKeys.messages(machine, session.id),
      });
    },
    onError: (_, { id, text }) => {
      changeSent(key, (sent) => sent.filter((one) => one.id !== id));
      writeDraft(key, (since) => (since ? `${text}\n${since}` : text));
    },
  });
  const choose = useMutation({
    mutationFn: (input: { choice: QuickChoice; since: Date }) =>
      sessionsApi.choose({ machine, session: session.id, ...input }),
  });
  const answer = useMutation({
    mutationFn: (input: { text: string; free: number; since: Date }) =>
      sessionsApi.answer({ machine, session: session.id, ...input }),
  });

  // Claude takes a moment to move on once it has the answer. If it does not, the answer can be sent again.
  const { reset: forgetAnswer } = answer;
  const answered = answer.data?.entered === true;
  useEffect(() => {
    if (!answered) return;
    const timer = setTimeout(forgetAnswer, answerLimit);
    return () => clearTimeout(timer);
  }, [answered, forgetAnswer]);

  const canSend = draft.trim() !== "" && !say.isPending;
  const anotherQuestion =
    session.status === "waiting" &&
    (choose.variables ?? answer.variables)?.since.getTime() !==
      session.statusSince.getTime();

  return {
    draft,
    write(text: string) {
      writeDraft(key, () => text);
      setQueued(false);
      setRefused(false);
      choose.reset();
      answer.reset();
      if (!say.isPending) say.reset();
    },
    send({ now = false } = {}) {
      if (!canSend) return;
      // Without a terminal the text arrives as a message, which Claude Code never runs as a command.
      if (!session.terminalId && isCommand(draft)) return setRefused(true);
      choose.reset();
      answer.reset();
      writeDraft(key, () => "");
      say.mutate({
        id: Date.now(),
        text: draft,
        atWork: session.status === "busy",
        now,
      });
    },
    canSend,
    isSending: say.isPending,
    queued: queued && session.status === "busy",
    sendNow: () => hurry.mutate(session.statusSince),
    isHurrying: hurry.isPending,
    failure:
      refused && !session.terminalId
        ? "command"
        : say.data?.entered === false || answer.data?.entered === false
          ? session.terminalId
            ? "typed"
            : "unseen"
          : (failureOf(say.error) ??
            (anotherQuestion
              ? undefined
              : failureOf(choose.error ?? answer.error)) ??
            (failureOf(hurry.error) === "changed"
              ? undefined
              : failureOf(hurry.error))),
    answer(text: string, free: number) {
      say.reset();
      choose.reset();
      answer.mutate({ text, free, since: session.statusSince });
    },
    isAnswering: !anotherQuestion && (answer.isPending || answered),
    choose(choice: QuickChoice) {
      say.reset();
      answer.reset();
      choose.mutate({ choice, since: session.statusSince });
    },
  };
}
