import { useNavigate } from "@tanstack/react-router";
import { useState, type FormEvent } from "react";
import { ApiError } from "@/lib/api";
import { requestFor, shellTarget } from "@/lib/terminal-stream";
import { useCreateTerminal, useProfiles } from "./use-terminals";

function failureOf(error: Error | null): "folder" | "agent" | undefined {
  if (!error) return undefined;
  return error instanceof ApiError && error.status === 400 ? "folder" : "agent";
}

export function useTerminalLauncher() {
  const navigate = useNavigate();
  const profiles = useProfiles();
  const create = useCreateTerminal();
  const [target, setTarget] = useState(shellTarget);
  const [cwd, setCwd] = useState("");

  function submit(event: FormEvent) {
    event.preventDefault();
    create.mutate(requestFor(target, cwd), {
      onSuccess: (terminal) =>
        void navigate({ to: "/terminals/$id", params: { id: terminal.id } }),
    });
  }

  return {
    profiles: profiles.data ?? [],
    target,
    setTarget,
    cwd,
    setCwd,
    submit,
    isPending: create.isPending,
    failure: failureOf(create.error),
  };
}
