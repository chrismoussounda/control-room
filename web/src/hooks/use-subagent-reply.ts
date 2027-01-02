import { useMutation, useQueryClient } from "@tanstack/react-query";
import { sessionsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import type { Session } from "@/lib/session-schema";
import { subagentAddress, type SubagentPlace } from "@/lib/subagent-place";
import { useDraftStore } from "@/stores/drafts";
import { useSentStore } from "@/stores/sent-messages";
import type { Held } from "./use-session-messages";
import { failureOf, type ReplyFailure } from "./use-reply";

export function useSubagentReply(
  machine: string,
  place: SubagentPlace,
  session: Session,
) {
  const queryClient = useQueryClient();
  const key = `${machine}/${subagentAddress(place)}`;
  const messages = queryKeys.messages(machine, place.session, place.subagent);
  const draft = useDraftStore((state) => state.drafts[key] ?? "");
  const writeDraft = useDraftStore((state) => state.write);
  const changeSent = useSentStore((state) => state.change);

  const say = useMutation({
    mutationFn: ({ text }: { id: number; text: string }) =>
      sessionsApi.say({ machine, ...place, text }),
    onMutate: ({ id, text }) => {
      const held = queryClient.getQueryData<Held>(messages);
      changeSent(key, (sent) => [
        ...sent,
        {
          id,
          text,
          sentAt: Date.now(),
          after: held?.conversation?.messages.at(-1)?.id,
          accepted: false,
        },
      ]);
    },
    onSuccess: ({ entered }, { id }) => {
      changeSent(key, (sent) =>
        entered
          ? sent.map((one) =>
              one.id === id ? { ...one, accepted: true } : one,
            )
          : sent.filter((one) => one.id !== id),
      );
      void queryClient.invalidateQueries({ queryKey: messages });
    },
    onError: (_, { id, text }) => {
      changeSent(key, (sent) => sent.filter((one) => one.id !== id));
      writeDraft(key, (since) => (since ? `${text}\n${since}` : text));
    },
  });
  const failure: ReplyFailure | undefined =
    say.data?.entered === false
      ? session.terminalId
        ? "typed"
        : "unseen"
      : failureOf(say.error);
  const canSend = draft.trim() !== "" && !say.isPending;

  return {
    draft,
    write(text: string) {
      writeDraft(key, () => text);
      if (!say.isPending) say.reset();
    },
    send() {
      if (!canSend) return;
      writeDraft(key, () => "");
      say.mutate({ id: Date.now(), text: draft });
    },
    canSend,
    isSending: say.isPending,
    failure,
  };
}
