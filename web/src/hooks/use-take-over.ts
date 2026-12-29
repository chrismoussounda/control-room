import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { ApiError, sessionsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import { groupOf } from "@/lib/session-order";
import type { Session } from "@/lib/session-schema";
import type { Terminal } from "@/lib/terminal-schema";
import { useTerminal } from "./use-terminals";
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
  const queryClient = useQueryClient();
  const confirm = useTwoPress<true>();
  const armed = confirm.armed === true;
  const take = useMutation({
    mutationFn: (confirmed: boolean) =>
      sessionsApi.takeOver({ machine, session, confirmed }),
    onSuccess: (terminal) => {
      queryClient.setQueryData<Terminal[]>(
        queryKeys.terminals(machine),
        (known) => known && [...known, terminal],
      );
      void queryClient.invalidateQueries({
        queryKey: queryKeys.terminals(machine),
      });
    },
    onError: (error) => {
      // It began to work after this page last heard of it.
      if (atWork(error)) confirm.press(true, () => {});
    },
  });

  const started = useTerminal(machine, take.data?.id);
  const stopped = started.missing || started.terminal?.exited === true;

  const { reset } = take;
  const arrived = take.isSuccess && current?.terminalId !== undefined;
  useEffect(() => {
    if (arrived) reset();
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
    startingIn: arrived || stopped ? undefined : take.data?.id,
    failure: stopped && !arrived ? ("stopped" as const) : failureOf(take.error),
  };
}
