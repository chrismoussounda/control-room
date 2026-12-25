import { exitMessageSchema, readyMessageSchema } from "./terminal-schema";

const firstDelay = 1_000;
const longestDelay = 30_000;

export function streamUrl(id: string, origin: string): string {
  const url = new URL(
    `/api/terminals/${encodeURIComponent(id)}/stream`,
    origin,
  );
  url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
  return url.toString();
}

export function reconnectDelay(attempt: number): number {
  return Math.min(firstDelay * 2 ** attempt, longestDelay);
}

export function exitCodeOf(frame: string): number | undefined {
  try {
    const message = exitMessageSchema.safeParse(JSON.parse(frame));
    return message.success ? message.data.code : undefined;
  } catch {
    return undefined;
  }
}

export function endsReplay(frame: string): boolean {
  try {
    return readyMessageSchema.safeParse(JSON.parse(frame)).success;
  } catch {
    return false;
  }
}

// The agent drops a connection that sends a frame over 64 KB, which a large paste would be.
const inputFrameSize = 16 * 1024;

export function inputFrames(
  input: Uint8Array<ArrayBuffer>,
): Uint8Array<ArrayBuffer>[] {
  const frames = [];
  for (let start = 0; start < input.length; start += inputFrameSize)
    frames.push(input.subarray(start, start + inputFrameSize));
  return frames;
}

export function resizeFrame(cols: number, rows: number): string {
  return JSON.stringify({ type: "resize", cols, rows });
}

export const shellTarget = "shell";

export function requestFor(target: string, cwd: string) {
  const folder = cwd.trim();
  return target === shellTarget
    ? ({ kind: "shell", cwd: folder } as const)
    : ({ kind: "claude", profile: target, cwd: folder } as const);
}
