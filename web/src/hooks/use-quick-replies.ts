import { useEffect, useState } from "react";

const answerLimit = 3_000;
const settleTime = 700;

// Until the hub shows what an answer changed, a second tap could answer the next question unread.
export function useQuickReplies<Reply>(press: (reply: Reply) => void) {
  const [held, setHeld] = useState(false);

  // The buttons take the place of what was there: a tap already on its way was not meant for them.
  const [settled, setSettled] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => setSettled(true), settleTime);
    return () => clearTimeout(timer);
  }, []);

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
    held: held || !settled,
  };
}
