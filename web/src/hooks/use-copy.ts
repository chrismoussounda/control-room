import { useEffect, useState } from "react";

const toldFor = 3_000;

export function useCopy() {
  const [told, setTold] = useState<{ state: "copied" | "failed" }>();

  useEffect(() => {
    if (!told) return;
    const timer = setTimeout(() => setTold(undefined), toldFor);
    return () => clearTimeout(timer);
  }, [told]);

  async function copy(text: string) {
    try {
      await navigator.clipboard.writeText(text);
      setTold({ state: "copied" });
    } catch {
      setTold({ state: "failed" });
    }
  }

  return { state: told?.state, copy };
}
