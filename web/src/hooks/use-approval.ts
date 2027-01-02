import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { ApiError, approvalsApi } from "@/lib/api";
import { diffFiles } from "@/lib/git-diff";
import { queryKeys } from "@/lib/query-keys";
import { useTwoPress } from "./use-two-press";

function failureOf(
  error: Error | null,
):
  | "gone"
  | "changed"
  | "answered"
  | "passkey"
  | "offline"
  | "agent"
  | undefined {
  if (!error) return undefined;
  // The browser says so when the prompt is closed or runs out of time.
  if (error instanceof DOMException) return "passkey";
  if (!(error instanceof ApiError)) return "offline";
  if (error.status === 400 || error.status === 403) return "passkey";
  if (error.status === 404) return "gone";
  if (error.status === 409) return "changed";
  if (error.status === 410) return "answered";
  if (error.status === 503) return "offline";
  return "agent";
}

export function useApproval(machine: string, id: string) {
  const queryClient = useQueryClient();
  const [word, setWord] = useState("");
  const confirm = useTwoPress<true>();
  const { data, error, isPending } = useQuery({
    queryKey: queryKeys.approval(machine, id),
    queryFn: () => approvalsApi.get(machine, id),
    // What is read here is what the yes is for: it must not change under the reader.
    staleTime: Infinity,
    retry: false,
  });
  const answer = useMutation({
    mutationFn: (yes: boolean) =>
      yes && data?.passkey
        ? approvalsApi.yesWithPasskey({
            machine,
            id,
            word: word.trim(),
            seal: data.seal,
          })
        : approvalsApi.answer({ machine, id, yes, word: word.trim() }),
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({
          queryKey: queryKeys.approvals(machine),
        }),
        queryClient.invalidateQueries({ queryKey: queryKeys.journal }),
      ]),
  });
  const files = useMemo(() => diffFiles(data?.diff.text ?? ""), [data]);

  return {
    approval: data,
    files,
    isPending,
    failure: failureOf(error ?? answer.error),
    word,
    setWord,
    armed: confirm.armed === true,
    disabled: answer.isPending,
    given: answer.isSuccess ? (answer.variables ? "yes" : "no") : undefined,
    sayYes: () =>
      data?.passkey
        ? answer.mutate(true)
        : confirm.press(true, () => answer.mutate(true)),
    sayNo: () => answer.mutate(false),
  } as const;
}
