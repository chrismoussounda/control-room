import { useEffect, useState } from "react";

const answerLimit = 3_000;

// Until the hub shows what an answer changed, a second tap could answer the next question unread.
export function useQuickReplies<Reply>(press: (reply: Reply) => void) {
  const [held, setHeld] = useState(false);

  useEffect(() => {
    if (!held) return;
    const timer = setTimeout(() => setHeld(false), answerLimit);
    return () => clearTimeout(timer);
  }, [held]);

  return {
    choose(choice: Reply) {
      setHeld(true);
      press(choice);
    },
    held,
  };
}
