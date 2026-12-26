import { useEffect, useState } from "react";

const armedFor = 4_000;

// For actions that cannot be undone: the first press arms the control, the second one acts.
export function useTwoPress<Key>() {
  const [armed, setArmed] = useState<Key>();

  useEffect(() => {
    if (armed === undefined) return;
    const timer = setTimeout(() => setArmed(undefined), armedFor);
    return () => clearTimeout(timer);
  }, [armed]);

  function press(key: Key, act: () => void) {
    if (armed !== key) return setArmed(key);
    setArmed(undefined);
    act();
  }

  return { armed, press };
}
