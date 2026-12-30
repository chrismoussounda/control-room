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
import { findSession } from "@/lib/session-order";
import { useChannelStore } from "@/stores/channel";
import { useSentStore } from "@/stores/sent-messages";

const refreshEvery = 2_000;
// Claude Code writes a message soon after it is sent.
const awaitingEvery = 500;
const awaitedFor = 10_000;

export type Held = {
  conversation?: Conversation;
  state: "fresh" | "unwritten" | "failed";
  // The status the session had, by its start, when the conversation was last read.
  readDuring?: number;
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
      const readDuring = findSession(
        useChannelStore.getState().sessions[machine],
        session,
      )?.statusSince.getTime();
      try {
        const page = await sessionsApi.messages({
          machine,
          session,
          at: from && { transcript: from.transcript, after: from.to },
        });
        // An older page may have come in meanwhile.
        return {
          conversation: withNewer(held(), page),
          state: "fresh",
          readDuring,
        };
      } catch (error) {
        const status = error instanceof ApiError ? error.status : undefined;
        if (status === 401) throw error;
        const conversation = held();
        const unwritten = status === 404 && !conversation;
        return {
          conversation,
          state: unwritten ? "unwritten" : "failed",
          readDuring: queryClient.getQueryData<Held>(queryKey)?.readDuring,
        };
      }
    },
    refetchInterval: () => {
      const sent = useSentStore.getState().sent[`${machine}/${session}`] ?? [];
      return sent.some(({ sentAt }) => Date.now() - sentAt < awaitedFor)
        ? awaitingEvery
        : refreshEvery;
    },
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
        readDuring: current?.readDuring,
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
    readDuring: newest.data?.readDuring,
    isPending: newest.isPending,
    unwritten: newest.data?.state === "unwritten",
    failed: newest.data?.state === "failed",
    hasOlder: (conversation?.from ?? 0) > 0,
    loadOlder: () => conversation && older.mutate(conversation),
    loadingOlder: older.isPending,
    olderFailed: older.isError,
  };
}
