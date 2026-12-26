import { useEffect, useState } from "react";
import type { TerminalKey } from "@/lib/terminal-keys";

const answerLimit = 3_000;

// Until the hub shows what an answer changed, a second tap could answer the next question unread.
export function useQuickReplies(press: (key: TerminalKey) => void) {
  const [held, setHeld] = useState(false);

  useEffect(() => {
    if (!held) return;
    const timer = setTimeout(() => setHeld(false), answerLimit);
    return () => clearTimeout(timer);
  }, [held]);

  return {
    choose(choice: TerminalKey) {
      setHeld(true);
      press(choice);
    },
    held,
  };
}
