import { describe, expect, it } from "vitest";
import { inputFrames, reconnectDelay, requestFor } from "./terminal-stream";

describe("reconnectDelay", () => {
  it("doubles from one second and stops at thirty", () => {
    expect([0, 1, 2, 5, 12].map(reconnectDelay)).toEqual([
      1_000, 2_000, 4_000, 30_000, 30_000,
    ]);
  });
});

describe("inputFrames", () => {
  it("splits a large paste into frames the agent accepts, in order", () => {
    const paste = new Uint8Array(40_000).map((_, index) => index % 251);

    const frames = inputFrames(paste);

    expect(frames.map((frame) => frame.length)).toEqual([
      16_384, 16_384, 7_232,
    ]);
    expect(frames.flatMap((frame) => [...frame])).toEqual([...paste]);
  });

  it("sends a key press as one frame", () => {
    expect(inputFrames(new Uint8Array([13]))).toHaveLength(1);
  });
});

describe("requestFor", () => {
  it("asks for a shell or for a Claude session of a profile", () => {
    expect(requestFor("shell", "  C:\\work ")).toEqual({
      kind: "shell",
      cwd: "C:\\work",
    });
    expect(requestFor("claude-profile3", "")).toEqual({
      kind: "claude",
      profile: "claude-profile3",
      cwd: "",
    });
  });
});
