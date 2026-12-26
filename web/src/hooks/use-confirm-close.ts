import { useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";
import { useCloseTerminal } from "./use-terminals";

const armedFor = 4_000;

// Closing ends the program in the terminal, so the page asks for a second press.
export function useConfirmClose(machine: string, id: string) {
  const navigate = useNavigate();
  const close = useCloseTerminal();
  const [armed, setArmed] = useState(false);

  useEffect(() => {
    if (!armed) return;
    const timer = setTimeout(() => setArmed(false), armedFor);
    return () => clearTimeout(timer);
  }, [armed]);

  function press() {
    if (!armed) return setArmed(true);
    close.mutate(
      { machine, id },
      { onSuccess: () => void navigate({ to: "/" }) },
    );
  }

  return { armed, press, isPending: close.isPending };
}
