import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo } from "react";
import { ApiError, sessionsApi } from "@/lib/api";
import {
  conversationEntries,
  withNewer,
  withOlder,
  type Conversation,
} from "@/lib/conversation";
import { queryKeys } from "@/lib/query-keys";

const refreshEvery = 2_000;

export type Held = {
  conversation?: Conversation;
  state: "fresh" | "unwritten" | "failed";
};

export function useSessionMessages(machine: string, session: string) {
  const queryClient = useQueryClient();
  const queryKey = queryKeys.messages(machine, session);
  const held = () => queryClient.getQueryData<Held>(queryKey)?.conversation;

  // A query without data forgets its error at each new try, which would make the page blink: how the
  // last try ended is kept as data instead.
  const newest = useQuery({
    queryKey,
    queryFn: async (): Promise<Held> => {
      const from = held();
      try {
        const page = await sessionsApi.messages({
          machine,
          session,
          at: from && { transcript: from.transcript, after: from.to },
        });
        // An older page may have come in meanwhile.
        return { conversation: withNewer(held(), page), state: "fresh" };
      } catch (error) {
        const status = error instanceof ApiError ? error.status : undefined;
        if (status === 401) throw error;
        const conversation = held();
        const unwritten = status === 404 && !conversation;
        return { conversation, state: unwritten ? "unwritten" : "failed" };
      }
    },
    refetchInterval: refreshEvery,
  });

  const older = useMutation({
    mutationFn: ({ transcript, from }: Conversation) =>
      sessionsApi.messages({
        machine,
        session,
        at: { transcript, before: from },
      }),
    onSuccess: (page) =>
      queryClient.setQueryData<Held>(queryKey, (current) => ({
        state: current?.state ?? "fresh",
        conversation: withOlder(current?.conversation, page),
      })),
  });

  const conversation = newest.data?.conversation;
  const entries = useMemo(
    () => conversationEntries(conversation?.messages ?? []),
    [conversation],
  );

  const transcript = conversation?.transcript ?? "";
  const from = useMemo(
    () => ({ machine, session, transcript }),
    [machine, session, transcript],
  );

  return {
    conversation,
    entries,
    from,
    isPending: newest.isPending,
    unwritten: newest.data?.state === "unwritten",
    failed: newest.data?.state === "failed",
    hasOlder: (conversation?.from ?? 0) > 0,
    loadOlder: () => conversation && older.mutate(conversation),
    loadingOlder: older.isPending,
    olderFailed: older.isError,
  };
}
