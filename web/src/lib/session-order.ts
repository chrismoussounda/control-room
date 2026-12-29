import type { Session } from "./session-schema";

export const sessionGroups = ["waiting", "active", "idle"] as const;
export type SessionGroup = (typeof sessionGroups)[number];

export function groupOf(status: string): SessionGroup {
  if (status === "waiting") return "waiting";
  return status === "busy" || status === "shell" ? "active" : "idle";
}

// A session can be open twice: the agent answers for the one in a terminal, then the one heard of last.
export function findSession(
  sessions: Session[] | undefined,
  id: string,
): Session | undefined {
  return sessions
    ?.filter((session) => session.id === id)
    .sort(
      (a, b) =>
        Number(Boolean(b.terminalId)) - Number(Boolean(a.terminalId)) ||
        b.statusSince.getTime() - a.statusSince.getTime(),
    )[0];
}

export function waitingCount(sessions: Session[] | undefined): number {
  return (sessions ?? []).filter(
    (session) => groupOf(session.status) === "waiting",
  ).length;
}

export function groupSessions<T extends Session>(
  sessions: T[],
): { group: SessionGroup; sessions: T[] }[] {
  return sessionGroups
    .map((group) => ({
      group,
      sessions: sessions
        .filter((session) => groupOf(session.status) === group)
        .sort((a, b) => a.statusSince.getTime() - b.statusSince.getTime()),
    }))
    .filter((entry) => entry.sessions.length > 0);
}
