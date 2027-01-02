import { useNavigate } from "@tanstack/react-router";
import { useState, type FormEvent } from "react";
import { ApiError } from "@/lib/api";
import {
  requestFor,
  shellTarget,
  targetKey,
  targetOf,
} from "@/lib/launch-target";
import { profileRooms } from "@/lib/profile-room";
import { sessionFolders } from "@/lib/session-folders";
import { useChannelStore } from "@/stores/channel";
import { useMachineScope } from "./use-machines";
import { useNow } from "./use-now";
import { usePane } from "./use-pane";
import { useCreateTerminal, useProfiles } from "./use-terminals";

const clockEvery = 60_000;

type Failure = "folder" | "offline" | "agent";

function failureOf(error: Error | null): Failure | undefined {
  if (!error) return undefined;
  if (!(error instanceof ApiError)) return "agent";
  if (error.status === 400) return "folder";
  return error.status === 503 ? "offline" : "agent";
}

export function useTerminalLauncher() {
  const navigate = useNavigate();
  const { shown, several } = useMachineScope();
  const pane = usePane();
  const create = useCreateTerminal(
    pane && ((machine, { id }) => pane.openTerminal(machine, id)),
  );
  const [chosen, setChosen] = useState<string>();
  const [wantsShell, setWantsShell] = useState(false);
  const [touched, setTouched] = useState(false);
  const [held, setHeld] = useState<Record<string, string>>({});
  const [cwd, setCwd] = useState("");
  const now = useNow(clockEvery);
  const profiles = useProfiles(shown);

  const machine =
    shown.find((candidate) => candidate.id === chosen) ??
    shown.find((candidate) => candidate.online) ??
    shown[0];
  const canOpen = machine?.online ?? false;
  const known = machine && profiles[machine.id];
  const offered = [shellTarget, ...(known?.profiles ?? [])];
  const current =
    [machine && held[machine.id], wantsShell ? shellTarget : known?.best].find(
      (name) => name && offered.includes(name),
    ) ?? shellTarget;
  // A form that is being filled in must not move to another profile when the best one changes.
  if (touched && machine && known && !(machine.id in held))
    setHeld({ ...held, [machine.id]: current });
  const sessions = useChannelStore((state) => state.sessions);
  const folders = sessionFolders(machine && sessions[machine.id]);

  function submit(event: FormEvent) {
    event.preventDefault();
    if (!machine) return;
    create.mutate(
      { machine: machine.id, request: requestFor(current, cwd) },
      pane
        ? {}
        : {
            onSuccess: (terminal) =>
              void navigate({
                to: "/machines/$machineId/terminals/$id",
                params: { machineId: machine.id, id: terminal.id },
              }),
          },
    );
  }

  return {
    several,
    machine: machine?.name,
    canOpen,
    groups: shown.map(({ id, name, online }) => {
      const answer = profiles[id];
      return {
        id,
        name,
        online,
        shell: targetKey({ machine: id, target: shellTarget }),
        profiles: (answer?.profiles ?? []).map((profile) => ({
          key: targetKey({ machine: id, target: profile }),
          name: profile,
          signedOut: answer?.signedOut.includes(profile) ?? false,
        })),
        rooms: online && answer ? profileRooms(answer, now) : [],
      };
    }),
    signedOut: known?.signedOut.includes(current) ?? false,
    target: machine && targetKey({ machine: machine.id, target: current }),
    setTarget: (key: string) => {
      const next = targetOf(key);
      setChosen(next.machine);
      setWantsShell(next.target === shellTarget);
      setHeld({ ...held, [next.machine]: next.target });
      setTouched(true);
    },
    cwd,
    setCwd: (next: string) => {
      // A form that is being filled in must not move to another machine when this one drops.
      if (machine?.online) {
        setChosen(machine.id);
        setTouched(true);
      }
      setCwd(next);
    },
    folders,
    submit,
    isPending: create.isPending,
    failure: canOpen ? failureOf(create.error) : ("offline" as const),
  };
}
