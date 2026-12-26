import type { Session } from "./session-schema";

export const sessionGroups = ["waiting", "active", "idle"] as const;
export type SessionGroup = (typeof sessionGroups)[number];

export function groupOf(status: string): SessionGroup {
  if (status === "waiting") return "waiting";
  return status === "busy" || status === "shell" ? "active" : "idle";
}

export function waitingCount(sessions: Session[] | undefined): number {
  return (sessions ?? []).filter(
    (session) => groupOf(session.status) === "waiting",
  ).length;
}

export function groupSessions(
  sessions: Session[],
): { group: SessionGroup; sessions: Session[] }[] {
  return sessionGroups
    .map((group) => ({
      group,
      sessions: sessions
        .filter((session) => groupOf(session.status) === group)
        .sort((a, b) => a.statusSince.getTime() - b.statusSince.getTime()),
    }))
    .filter((entry) => entry.sessions.length > 0);
}
