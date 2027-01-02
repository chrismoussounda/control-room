import { useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";
import { ApiError } from "@/lib/api";
import { useTerminalSession } from "./use-terminal-session";
import { useCreateTerminal, useProfiles } from "./use-terminals";

// Claude Code may ask something of its own before it lists the session: only its terminal shows that.
const listedWithin = 8_000;

export function useNewSession(machine: string, folder: string) {
  const navigate = useNavigate();
  const create = useCreateTerminal();
  const known = useProfiles([{ id: machine, online: true }])[machine];
  const [chosen, setChosen] = useState<string>();
  const offered = (known?.profiles ?? []).filter(
    (profile) => !known?.signedOut.includes(profile),
  );
  const profile =
    [chosen, known?.best].find((name) => name && offered.includes(name)) ??
    offered.at(0);

  const terminal = create.data?.id;
  const session = useTerminalSession(machine, terminal ?? "");
  useEffect(() => {
    if (!terminal) return;
    if (session) {
      void navigate({
        to: "/machines/$machineId/sessions/$id",
        params: { machineId: machine, id: session },
      });
      return;
    }
    const timer = setTimeout(
      () =>
        void navigate({
          to: "/machines/$machineId/terminals/$id",
          params: { machineId: machine, id: terminal },
        }),
      listedWithin,
    );
    return () => clearTimeout(timer);
  }, [terminal, session, machine, navigate]);

  return {
    offered,
    profile,
    choose: setChosen,
    opening: create.isPending || terminal !== undefined,
    open() {
      if (profile)
        create.mutate({
          machine,
          request: { kind: "claude", profile, cwd: folder },
        });
    },
    failure:
      create.error &&
      (create.error instanceof ApiError && create.error.status === 503
        ? ("offline" as const)
        : ("agent" as const)),
  };
}
