import { useNavigate } from "@tanstack/react-router";
import { useState, type FormEvent } from "react";
import { ApiError } from "@/lib/api";
import { sessionFolders } from "@/lib/session-folders";
import { requestFor, shellTarget } from "@/lib/terminal-stream";
import { useChannelStore } from "@/stores/channel";
import { useMachineScope } from "./use-machines";
import { useCreateTerminal, useProfiles } from "./use-terminals";

type Failure = "folder" | "offline" | "agent";

function failureOf(error: Error | null): Failure | undefined {
  if (!error) return undefined;
  if (!(error instanceof ApiError)) return "agent";
  if (error.status === 400) return "folder";
  return error.status === 503 ? "offline" : "agent";
}

export function useTerminalLauncher() {
  const navigate = useNavigate();
  const { machines, selected, several } = useMachineScope();
  const create = useCreateTerminal();
  const [chosen, setChosen] = useState<string>();
  const [target, setTarget] = useState(shellTarget);
  const [cwd, setCwd] = useState("");

  const machine =
    selected ??
    machines.find((candidate) => candidate.id === chosen) ??
    machines.find((candidate) => candidate.online) ??
    machines[0];
  const canOpen = machine?.online ?? false;
  const profiles = useProfiles(canOpen ? machine.id : undefined).data ?? [];
  const current = profiles.includes(target) ? target : shellTarget;
  const sessions = useChannelStore((state) => state.sessions);
  const folders = sessionFolders(machine && sessions[machine.id]);

  // A form that is being filled in must not move to another machine when this one drops.
  const stay = () => {
    if (machine?.online) setChosen(machine.id);
  };

  function submit(event: FormEvent) {
    event.preventDefault();
    if (!machine) return;
    create.mutate(
      { machine: machine.id, request: requestFor(current, cwd) },
      {
        onSuccess: (terminal) =>
          void navigate({
            to: "/machines/$machineId/terminals/$id",
            params: { machineId: machine.id, id: terminal.id },
          }),
      },
    );
  }

  return {
    machines,
    asksMachine: several && !selected,
    machine: machine?.id,
    setMachine: setChosen,
    canOpen,
    profiles,
    target: current,
    setTarget: (next: string) => {
      stay();
      setTarget(next);
    },
    cwd,
    setCwd: (next: string) => {
      stay();
      setCwd(next);
    },
    folders,
    submit,
    isPending: create.isPending,
    failure: canOpen ? failureOf(create.error) : ("offline" as const),
  };
}
