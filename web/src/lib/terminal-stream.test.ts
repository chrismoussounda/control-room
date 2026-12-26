import { describe, expect, it } from "vitest";
import {
  controlMessageOf,
  inputFrames,
  reconnectDelay,
  requestFor,
  resizeFrame,
  streamUrl,
} from "./terminal-stream";

describe("streamUrl", () => {
  it("points a web socket at the stream of the terminal", () => {
    expect(streamUrl("ab12", "http://localhost:5173")).toBe(
      "ws://localhost:5173/api/terminals/ab12/stream",
    );
    expect(streamUrl("ab12", "https://regie.example")).toBe(
      "wss://regie.example/api/terminals/ab12/stream",
    );
  });
});

describe("reconnectDelay", () => {
  it("doubles from one second and stops at thirty", () => {
    expect([0, 1, 2, 5, 12].map(reconnectDelay)).toEqual([
      1_000, 2_000, 4_000, 30_000, 30_000,
    ]);
  });
});

describe("controlMessageOf", () => {
  it("reads the messages of the agent", () => {
    expect(controlMessageOf('{"type":"exit","code":5}')).toEqual({
      type: "exit",
      code: 5,
    });
    expect(controlMessageOf('{"type":"ready","answers":false}')).toEqual({
      type: "ready",
      answers: false,
    });
    expect(controlMessageOf('{"type":"answers","value":true}')).toEqual({
      type: "answers",
      value: true,
    });
    expect(controlMessageOf('{"type":"replay","answer":true}')).toEqual({
      type: "replay",
      answer: true,
    });
  });

  it("ignores anything else", () => {
    expect(
      controlMessageOf('{"type":"resize","cols":80,"rows":24}'),
    ).toBeUndefined();
    expect(controlMessageOf('{"type":"ready"}')).toBeUndefined();
    expect(controlMessageOf("not json")).toBeUndefined();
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

describe("resizeFrame", () => {
  it("is the control message the agent reads", () => {
    expect(JSON.parse(resizeFrame(100, 40))).toEqual({
      type: "resize",
      cols: 100,
      rows: 40,
    });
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
