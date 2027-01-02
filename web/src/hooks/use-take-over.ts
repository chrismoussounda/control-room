import { useMutation } from "@tanstack/react-query";
import { useEffect } from "react";
import { ApiError, sessionsApi } from "@/lib/api";
import { groupOf } from "@/lib/session-order";
import type { Session } from "@/lib/session-schema";
import { useResumedIn } from "@/stores/resumed";
import { useKeepTerminal, useTerminal } from "./use-terminals";
import { useTwoPress } from "./use-two-press";

const atWork = (error: Error | null) =>
  error instanceof ApiError && error.status === 409;

function failureOf(
  error: Error | null,
): "closed" | "unresumable" | "offline" | "agent" | undefined {
  if (!error || atWork(error)) return undefined;
  if (error instanceof ApiError && error.status === 404) return "closed";
  if (error instanceof ApiError && error.status === 422) return "unresumable";
  if (error instanceof ApiError && error.status === 503) return "offline";
  return "agent";
}

export function useTakeOver(
  machine: string,
  session: string,
  current: Session | undefined,
) {
  const keepTerminal = useKeepTerminal(machine);
  const resumed = useResumedIn(machine, session);
  const confirm = useTwoPress<true>();
  const armed = confirm.armed === true;
  const take = useMutation({
    mutationFn: (confirmed: boolean) =>
      sessionsApi.takeOver({ machine, session, confirmed }),
    onSuccess: keepTerminal,
    onError: (error) => {
      // It began to work after this page last heard of it.
      if (atWork(error)) confirm.press(true, () => {});
    },
  });

  const startedIn = take.data?.id ?? resumed;
  const started = useTerminal(machine, startedIn);
  const stopped = started.missing || started.terminal?.exited === true;

  const { reset } = take;
  const arrived = startedIn !== undefined && current?.terminalId !== undefined;
  useEffect(() => {
    if (!arrived) return;
    reset();
  }, [arrived, reset]);

  function press() {
    if (!armed && groupOf(current?.status ?? "") === "idle")
      return take.mutate(false);
    confirm.press(true, () => take.mutate(true));
  }

  return {
    armed,
    press,
    isPending: take.isPending,
    // Claude can stop at a question of its own before it lists the session: only its terminal shows it.
    startingIn: arrived || stopped ? undefined : startedIn,
    resuming: resumed !== undefined,
    failure: stopped && !arrived ? ("stopped" as const) : failureOf(take.error),
  };
}
