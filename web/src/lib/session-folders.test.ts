import { expect, it } from "vitest";
import { sessionFolders } from "./session-folders";
import type { Session } from "./session-schema";

function session(cwd: string): Session {
  return {
    profile: "claude",
    pid: 1,
    id: cwd,
    name: "",
    cwd,
    status: "idle",
    startedAt: new Date(0),
    statusSince: new Date(0),
    contextTokens: 0,
  };
}

it("offers each folder once, in order, and no empty one", () => {
  const sessions = ["C:\\work\\shop", "C:\\work\\bank", "", "C:\\work\\shop"];
  expect(sessionFolders(sessions.map(session))).toEqual([
    "C:\\work\\bank",
    "C:\\work\\shop",
  ]);
});

it("offers nothing before the sessions are known", () => {
  expect(sessionFolders(undefined)).toEqual([]);
});
