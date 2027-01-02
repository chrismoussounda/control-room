export const queryKeys = {
  auth: ["auth"] as const,
  outdated: ["outdated"] as const,
  journal: ["journal"] as const,
  approvals: (machine: string) => ["approvals", machine] as const,
  approval: (machine: string, id: string) => ["approval", machine, id] as const,
  approvalChecks: (machine: string, id: string) =>
    ["approval", machine, id, "checks"] as const,
  checkLog: (machine: string, id: string, at: number) =>
    ["approval", machine, id, "checks", at] as const,
  absence: (machine: string) => ["absence", machine] as const,
  browser: (machine: string) => ["browser", machine] as const,
  busy: (machine: string) => ["busy", machine] as const,
  jobs: (machine: string) => ["jobs", machine] as const,
  load: (machine: string) => ["load", machine] as const,
  machines: ["machines"] as const,
  projects: (machine: string) => ["projects", machine] as const,
  handoff: (machine: string, project: string) =>
    ["projects", machine, project] as const,
  conversations: (machine: string, project: string) =>
    ["projects", machine, project, "conversations"] as const,
  files: (folder: { machine: string; project: string; at: string }) =>
    ["files", folder] as const,
  file: (file: { machine: string; project: string; at: string }) =>
    ["file", file] as const,
  search: (machine: string, project: string, text: string) =>
    ["search", machine, project, text] as const,
  changes: (machine: string, project: string) =>
    ["changes", machine, project] as const,
  changesDiff: (place: { machine: string; project: string; at: string }) =>
    ["changes", place.machine, place.project, place.at] as const,
  pulls: (machine: string) => ["pulls", machine] as const,
  push: ["push"] as const,
  mode: (machine: string, session: string) =>
    ["mode", machine, session] as const,
  usage: (machine: string, session: string) =>
    ["usage", machine, session] as const,
  asked: (machine: string, session: string, since: number) =>
    ["asked", machine, session, since] as const,
  asides: (machine: string, session: string) =>
    ["asides", machine, session] as const,
  commands: (machine: string, session: string) =>
    ["commands", machine, session] as const,
  dialog: (machine: string, session: string, since: number) =>
    ["dialog", machine, session, since] as const,
  messages: (machine: string, session: string, subagent = "") =>
    ["messages", machine, session, subagent] as const,
  subagents: (machine: string, session: string) =>
    ["subagents", machine, session] as const,
  terminals: (machine: string) => ["terminals", machine] as const,
  profiles: (machine: string) => ["profiles", machine] as const,
};
