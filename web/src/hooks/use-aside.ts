import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import { sessionsApi } from "@/lib/api";
import { useAsideStore } from "@/stores/asides";
import type { AsideExchange } from "@/lib/aside-schema";

const lookEvery = 1_000;
const longestAnswer = 180_000;
const none: AsideExchange[] = [];

const wait = (time: number) =>
  new Promise((resolve) => setTimeout(resolve, time));

export function useAside(machine: string, session: string) {
  const key = `${machine}/${session}`;
  const exchanges = useAsideStore((state) => state.exchanges[key] ?? none);
  const { add, settle } = useAsideStore.getState();
  const [open, setOpen] = useState(false);

  const ask = useMutation({
    mutationFn: async ({ question }: { id: number; question: string }) => {
      await sessionsApi.ask({ machine, session, question });
      for (const since = Date.now(); Date.now() - since < longestAnswer;) {
        await wait(lookEvery);
        const aside = await sessionsApi.aside({ machine, session });
        if (aside.state !== "answering") return aside;
      }
      throw new Error("no answer in time");
    },
    onMutate: ({ id, question }) =>
      add(key, { id, question, state: "answering", answer: "" }),
    onSuccess: (aside, { id }) => settle(key, id, aside),
    onError: (_, { id }) => settle(key, id, { state: "failed" }),
  });
  const close = useMutation({
    mutationFn: () => sessionsApi.closeAside({ machine, session }),
  });
  const isAnswering = exchanges.at(-1)?.state === "answering";

  return {
    exchanges,
    open,
    isAnswering,
    show: () => setOpen(true),
    ask(question: string) {
      setOpen(true);
      if (question && !isAnswering) ask.mutate({ id: Date.now(), question });
    },
    hide() {
      setOpen(false);
      if (exchanges.length > 0 && !isAnswering) close.mutate();
    },
  };
}
