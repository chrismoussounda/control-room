import { useMutation, useQuery } from "@tanstack/react-query";
import { sessionsApi, quickChoices, type QuickChoice } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import type { Session } from "@/lib/session-schema";

export function useOpenDialog(machine: string, session: Session | undefined) {
  const id = session?.id ?? "";
  const since = session?.statusSince.getTime() ?? 0;
  const { data: dialog } = useQuery({
    queryKey: queryKeys.dialog(machine, id, since),
    queryFn: () => sessionsApi.dialog({ machine, session: id }),
    enabled:
      session?.status === "waiting" &&
      session.waitingFor === "dialog open" &&
      Boolean(session.terminalId),
    retry: false,
  });
  const choose = useMutation({
    mutationFn: (input: { choice: QuickChoice; since: Date }) =>
      sessionsApi.choose({ machine, session: id, ...input }),
  });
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
