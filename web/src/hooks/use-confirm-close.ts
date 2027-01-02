import { useNavigate } from "@tanstack/react-router";
import { usePane } from "./use-pane";
import { useCloseTerminal } from "./use-terminals";
import { useTwoPress } from "./use-two-press";

export function useConfirmClose(machine: string, id: string) {
  const navigate = useNavigate();
  const pane = usePane();
  const close = useCloseTerminal();
  const confirm = useTwoPress<true>();

  function press() {
    confirm.press(true, () =>
      close.mutate(
        { machine, id },
        { onSuccess: () => (pane ? pane.close() : void navigate({ to: "/" })) },
      ),
    );
  }

  return { armed: confirm.armed === true, press, isPending: close.isPending };
}
