import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { sessionsApi } from "@/lib/api";
import {
  answerOf,
  noChoice,
  type AskedQuestion,
  type Choice,
} from "@/lib/asked-schema";
import { queryKeys } from "@/lib/query-keys";
import type { Session } from "@/lib/session-schema";

const lookAgain = 1_500;
const looks = 8;

export function useAsked(machine: string, session: Session | undefined) {
  const id = session?.id ?? "";
  const since = session?.statusSince.getTime() ?? 0;
  const waiting =
    session?.status === "waiting" && session.waitingFor === "input needed";
  const { data } = useQuery({
    queryKey: queryKeys.asked(machine, id, since),
    queryFn: () => sessionsApi.asked({ machine, session: id }),
    enabled: waiting,
    // The session can be listed as waiting a moment before its hook has written the question.
    refetchInterval: ({ state }) =>
      state.data || state.dataUpdateCount >= looks ? false : lookAgain,
    retry: false,
  });
  const asked = waiting ? (data ?? undefined) : undefined;
  const [held, setHeld] = useState<{
    id: string;
    choices: Record<string, Choice>;
  }>({ id: "", choices: {} });
  const choices = held.id === asked?.id ? held.choices : {};
  const choiceOf = ({ question }: AskedQuestion) =>
    choices[question] ?? noChoice;

  const answer = useMutation({
    mutationFn: (input: { id: string; answers: Record<string, string> }) =>
      sessionsApi.answerAsked({ machine, session: id, ...input }),
  });
  const send = (given: (question: AskedQuestion) => Choice) => {
    if (!asked) return;
    answer.mutate({
      id: asked.id,
      answers: Object.fromEntries(
        asked.questions.map((one) => [one.question, answerOf(one, given(one))]),
      ),
    });
  };
  const change = (question: AskedQuestion, choice: Choice) =>
    asked &&
    setHeld({
      id: asked.id,
      choices: { ...choices, [question.question]: choice },
    });
  const only = asked?.questions.length === 1 && !asked.questions[0].multiSelect;
  const mine = answer.variables?.id === asked?.id;

  return {
    asked,
    choiceOf,
    sendsAtOnce: only,
    pick(question: AskedQuestion, label: string) {
      const { picked, own } = choiceOf(question);
      if (only) return send(() => ({ picked: [label], own: "" }));
      if (!question.multiSelect)
        return change(question, { picked: [label], own: "" });
      change(question, {
        picked: picked.includes(label)
          ? picked.filter((one) => one !== label)
          : [...picked, label],
        own,
      });
    },
    write(question: AskedQuestion, own: string) {
      const { picked } = choiceOf(question);
      change(question, {
        picked: question.multiSelect || !own.trim() ? picked : [],
        own,
      });
    },
    send: () => send(choiceOf),
    canSend:
      asked?.questions.every((one) => answerOf(one, choiceOf(one)) !== "") ??
      false,
    isSending: mine && (answer.isPending || answer.isSuccess),
    failed: mine && answer.isError,
  };
}
