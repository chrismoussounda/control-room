import { useState } from "react";

export function useCopy() {
  const [state, setState] = useState<"copied" | "failed">();

  async function copy(text: string) {
    try {
      await navigator.clipboard.writeText(text);
      setState("copied");
    } catch {
      setState("failed");
    }
  }

  return { state, copy };
}
