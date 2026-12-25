import { describe, expect, it } from "vitest";
import { sessionsResponseSchema } from "./session-schema";

const wire = {
  profile: "claude-profile3",
  pid: 200,
  id: "b",
  name: "shop",
  cwd: "/work/shop",
  status: "waiting",
  waitingFor: "input needed",
  startedAt: "2026-12-25T10:00:00Z",
  statusSince: "2026-12-25T10:30:00.5Z",
  contextTokens: 176709,
};

describe("sessionsResponseSchema", () => {
  it("turns the wire dates into Date objects", () => {
    const { sessions } = sessionsResponseSchema.parse({ sessions: [wire] });

    expect(sessions[0].statusSince).toEqual(
      new Date("2026-12-25T10:30:00.500Z"),
    );
    expect(sessions[0].waitingFor).toBe("input needed");
  });

  it("accepts a status this version does not know", () => {
    const { sessions } = sessionsResponseSchema.parse({
      sessions: [{ ...wire, status: "compacting", waitingFor: undefined }],
    });

    expect(sessions[0].status).toBe("compacting");
  });

  it("rejects an answer without the session list", () => {
    expect(() => sessionsResponseSchema.parse({ error: "nope" })).toThrow();
  });
});
