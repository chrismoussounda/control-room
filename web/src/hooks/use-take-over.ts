import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { ApiError, sessionsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import { groupOf } from "@/lib/session-order";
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
  status: string | undefined,
) {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const confirm = useTwoPress<true>();
  const armed = confirm.armed === true;
  const take = useMutation({
    mutationFn: (confirmed: boolean) =>
      sessionsApi.takeOver({ machine, session, confirmed }),
    onSuccess: (terminal) => {
      void queryClient.invalidateQueries({
        queryKey: queryKeys.terminals(machine),
      });
      void navigate({
        to: "/machines/$machineId/terminals/$id",
        params: { machineId: machine, id: terminal.id },
      });
    },
    onError: (error) => {
      // It began to work after this page last heard of it.
      if (atWork(error)) confirm.press(true, () => {});
    },
  });

  function press() {
    if (!armed && groupOf(status ?? "") === "idle") return take.mutate(false);
    confirm.press(true, () => take.mutate(true));
  }

  return {
    armed,
    press,
    isPending: take.isPending,
    failure: failureOf(take.error),
  };
}
