import type { Session } from "./session-schema";

export function waitingFirst(sessions: Session[]): Session[] {
  return [...sessions].sort(
    (a, b) =>
      Number(b.status === "waiting") - Number(a.status === "waiting") ||
      a.statusSince.getTime() - b.statusSince.getTime(),
  );
}
