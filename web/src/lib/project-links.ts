import type { Project, Pull } from "./project-schema";
import type { Session } from "./session-schema";

export function pullsOf(project: Project, pulls: Pull[]): Pull[] {
  const names = new Set(project.repositories.map(({ name }) => name));
  names.delete("");
  return pulls.filter((pull) => names.has(pull.repository));
}

const comparable = (path: string) =>
  path.replaceAll("\\", "/").replace(/\/+$/, "").toLowerCase();

export function sessionsOf(project: Project, sessions: Session[]): Session[] {
  const folder = comparable(project.folder);
  return sessions.filter((session) => {
    const at = comparable(session.cwd);
    return at === folder || at.startsWith(`${folder}/`);
  });
}
