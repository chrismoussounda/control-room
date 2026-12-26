const firstDelay = 1_000;
const longestDelay = 30_000;

export function reconnectDelay(attempt: number): number {
  return Math.min(firstDelay * 2 ** attempt, longestDelay);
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

export const shellTarget = "shell";

export function requestFor(target: string, cwd: string) {
  const folder = cwd.trim();
  return target === shellTarget
    ? ({ kind: "shell", cwd: folder } as const)
    : ({ kind: "claude", profile: target, cwd: folder } as const);
}
