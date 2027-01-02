import { useMutation, useQueryClient } from "@tanstack/react-query";
import { sessionsApi, type ConversationSource } from "@/lib/api";
import { withWhole } from "@/lib/conversation";
import { queryKeys } from "@/lib/query-keys";
import type { Held } from "./use-session-messages";

export function useWholeMessage(from: ConversationSource, id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => sessionsApi.wholeMessage(from, id),
    onSuccess: (message) =>
      queryClient.setQueryData<Held>(
        queryKeys.messages(from.machine, from.session, from.subagent),
        (held) =>
          held?.conversation?.transcript === from.transcript
            ? { ...held, conversation: withWhole(held.conversation, message) }
            : held,
      ),
  });
}
