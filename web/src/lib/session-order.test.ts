import { expect, it } from "vitest";
import type { Session } from "./session-schema";
import { groupSessions, waitingCount } from "./session-order";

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

it("groups the sessions, the ones waiting first and the longest wait on top", () => {
  const sessions = [
    session("busy", "busy", "2026-12-25T09:00:00Z"),
    session("waiting-late", "waiting", "2026-12-25T11:00:00Z"),
    session("idle", "idle", "2026-12-25T08:00:00Z"),
    session("shell", "shell", "2026-12-25T07:00:00Z"),
    session("waiting-early", "waiting", "2026-12-25T10:00:00Z"),
    session("odd", "compacting", "2026-12-25T06:00:00Z"),
  ];

  expect(
    groupSessions(sessions).map((entry) => [
      entry.group,
      entry.sessions.map((s) => s.id),
    ]),
  ).toEqual([
    ["waiting", ["waiting-early", "waiting-late"]],
    ["active", ["shell", "busy"]],
    ["idle", ["odd", "idle"]],
  ]);
  expect(sessions[0].id).toBe("busy");
});

it("leaves out a group that has no session", () => {
  const groups = groupSessions([
    session("idle", "idle", "2026-12-25T08:00:00Z"),
  ]);

  expect(groups.map((entry) => entry.group)).toEqual(["idle"]);
});

it("counts the sessions that wait for the user", () => {
  expect(
    waitingCount([
      session("a", "waiting", "2026-12-25T08:00:00Z"),
      session("b", "busy", "2026-12-25T08:00:00Z"),
      session("c", "waiting", "2026-12-25T08:00:00Z"),
    ]),
  ).toBe(2);
  expect(waitingCount(undefined)).toBe(0);
});
