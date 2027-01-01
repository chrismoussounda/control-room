import type { Session } from "./session-schema";

export function sessionFolders(sessions: Session[] | undefined): string[] {
  const folders = new Set((sessions ?? []).map((session) => session.cwd));
  folders.delete("");
  return [...folders].sort((a, b) => a.localeCompare(b));
}
