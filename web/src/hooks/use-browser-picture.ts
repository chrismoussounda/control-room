import { useEffect, useState } from "react";
import { ApiError, browserApi } from "@/lib/api";
import { reconnectDelay } from "@/lib/terminal-stream";

export type PictureState = "connecting" | "open" | "reconnecting" | "gone";

function untilVisible(signal: AbortSignal) {
  return new Promise<void>((resolve) => {
    if (!document.hidden) return resolve();
    const done = () => {
      if (document.hidden && !signal.aborted) return;
      document.removeEventListener("visibilitychange", done);
      resolve();
    };
    document.addEventListener("visibilitychange", done, { signal });
    signal.addEventListener("abort", done, { once: true });
  });
}

// A kept space that opens again has the same address.
const reopenedEvery = 3_000;

const pause = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

export function useBrowserPicture(machine: string, space: string) {
  const [picture, setPicture] = useState<string>();
  const [state, setState] = useState<PictureState>("connecting");

  useEffect(() => {
    const stop = new AbortController();
    const { signal } = stop;

    async function follow() {
      let after = 0;
      let failures = 0;
      while (!signal.aborted) {
        await untilVisible(signal);
        try {
          const next = await browserApi.picture(machine, space, after, signal);
          failures = 0;
          setState("open");
          if (!next) continue;
          after = next.at;
          setPicture(`data:image/jpeg;base64,${next.jpeg}`);
        } catch (error) {
          if (signal.aborted) return;
          if (error instanceof ApiError && error.status === 404) {
            setState("gone");
            after = 0;
            await pause(reopenedEvery);
            continue;
          }
          setState("reconnecting");
          await pause(reconnectDelay(failures));
          failures += 1;
        }
      }
    }

    void follow();
    return () => stop.abort();
  }, [machine, space]);

  return { picture, state };
}
