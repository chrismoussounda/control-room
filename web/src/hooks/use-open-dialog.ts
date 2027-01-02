import { useMutation, useQuery } from "@tanstack/react-query";
import { useEffect } from "react";
import { sessionsApi, quickChoices, type QuickChoice } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import type { Session } from "@/lib/session-schema";

const offeredAgainAfter = 5_000;

export function useOpenDialog(machine: string, session: Session | undefined) {
  const id = session?.id ?? "";
  const since = session?.statusSince.getTime() ?? 0;
  const isOpen =
    session?.status === "waiting" &&
    session.waitingFor === "dialog open" &&
    Boolean(session.terminalId);
  const { data: dialog, refetch } = useQuery({
    queryKey: queryKeys.dialog(machine, id, since),
    queryFn: () => sessionsApi.dialog({ machine, session: id }),
    enabled: isOpen,
    retry: false,
  });
  const choose = useMutation({
    mutationFn: (input: { choice: QuickChoice; since: Date }) =>
      sessionsApi.choose({ machine, session: id, ...input }),
  });
  // The key was typed: Claude Code can still drop it, or open another dialog.
  const { isSuccess, reset } = choose;
  useEffect(() => {
    if (!isSuccess || !isOpen) return;
    const timer = setInterval(() => {
      // Until it is read again, another dialog can stand behind these choices.
      void refetch().then(({ isError }) => !isError && reset());
    }, offeredAgainAfter);
    return () => clearInterval(timer);
  }, [isSuccess, isOpen, reset, refetch]);
  const answeredThis = choose.variables?.since.getTime() === since;

  return {
    dialog: dialog?.since.getTime() === since ? dialog : undefined,
    choices: quickChoices,
    choose: (choice: QuickChoice) => {
      if (dialog) choose.mutate({ choice, since: dialog.since });
    },
    held: answeredThis && (choose.isPending || choose.isSuccess),
    failed: answeredThis && choose.isError,
  };
}
