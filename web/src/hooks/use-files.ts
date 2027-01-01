import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo } from "react";
import { ApiError, filesApi, type FilePlace } from "@/lib/api";
import { contentOf, joinPath, lastName } from "@/lib/file-view";
import { queryKeys } from "@/lib/query-keys";

const sizeLimit = 7 << 20;

export type FileFailure = "exists" | "big" | "name" | "failed";

function failureOf(error: unknown): FileFailure {
  const status = error instanceof ApiError ? error.status : 0;
  if (status === 409) return "exists";
  if (status === 413) return "big";
  return status === 400 || status === 404 ? "name" : "failed";
}

export function useFolder(folder: FilePlace) {
  const client = useQueryClient();
  const list = useQuery({
    queryKey: queryKeys.files(folder),
    queryFn: () => filesApi.list(folder),
  });
  const send = useMutation({
    mutationFn: async (files: File[]) => {
      const refused: { name: string; why: FileFailure }[] = [];
      for (const file of files) {
        try {
          if (file.size > sizeLimit) throw new ApiError(413);
          await filesApi.send(
            { ...folder, at: joinPath(folder.at, file.name) },
            file,
          );
        } catch (error) {
          refused.push({ name: file.name, why: failureOf(error) });
        }
      }
      return { sent: files.length - refused.length, refused };
    },
    onSettled: () =>
      client.invalidateQueries({ queryKey: queryKeys.files(folder) }),
  });

  return {
    entries: list.data?.entries,
    cut: list.data?.cut ?? false,
    isPending: list.isPending,
    isError: list.isError,
    send: (files: File[]) => files.length > 0 && send.mutate(files),
    isSending: send.isPending,
    outcome: send.isPending ? undefined : send.data,
  };
}

export function useFile(file: FilePlace) {
  const { data, isPending, error } = useQuery({
    queryKey: queryKeys.file(file),
    queryFn: () => filesApi.read(file),
    retry: false,
  });
  const content = useMemo(
    () => data && contentOf(file.at, data),
    [data, file.at],
  );
  const type = content?.kind === "picture" ? content.type : undefined;
  const picture = useMemo(
    () =>
      data && type
        ? URL.createObjectURL(new Blob([data], { type }))
        : undefined,
    [data, type],
  );

  return {
    content,
    picture,
    size: data?.length,
    isPending,
    failure: error ? failureOf(error) : undefined,
    download() {
      if (!data) return;
      const address = URL.createObjectURL(
        new Blob([data], { type: "application/octet-stream" }),
      );
      const link = document.createElement("a");
      link.href = address;
      link.download = lastName(file.at);
      link.click();
      setTimeout(() => URL.revokeObjectURL(address), 60_000);
    },
  };
}
