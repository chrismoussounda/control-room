import { expect, it } from "vitest";
import type { Session } from "./session-schema";
import { waitingFirst } from "./session-order";

function session(id: string, status: string, since: string): Session {
  return {
    profile: "claude",
    pid: 1,
    id,
    name: id,
    cwd: "/work",
    status,
    startedAt: new Date(0),
    statusSince: new Date(since),
    contextTokens: 0,
  };
}

it("puts waiting sessions first, the longest wait on top", () => {
  const sessions = [
    session("busy", "busy", "2026-12-25T09:00:00Z"),
    session("waiting-late", "waiting", "2026-12-25T11:00:00Z"),
    session("idle", "idle", "2026-12-25T08:00:00Z"),
    session("waiting-early", "waiting", "2026-12-25T10:00:00Z"),
  ];

  expect(waitingFirst(sessions).map((s) => s.id)).toEqual([
    "waiting-early",
    "waiting-late",
    "idle",
    "busy",
  ]);
  expect(sessions[0].id).toBe("busy");
});
