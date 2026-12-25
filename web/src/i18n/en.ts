import type { fr } from "./fr";

export const en: typeof fr = {
  app: {
    name: "Régie",
    connected: "Connected",
    disconnected: "Agent unreachable",
  },
  sessions: {
    title: "Sessions",
    subtitle_zero: "No open session",
    subtitle_one: "{{count}} open session",
    subtitle_other: "{{count}} open sessions",
    loading: "Loading sessions…",
    error: "Cannot reach the agent on this machine.",
    retry: "Try again",
    empty: "No Claude session is open on this machine.",
    columns: {
      name: "Session",
      profile: "Profile",
      status: "Status",
      since: "Since",
      context: "Context",
      folder: "Folder",
    },
    status: {
      idle: "Idle",
      busy: "Working",
      shell: "Running a command",
      waiting: "Waiting for you",
    },
    context: "{{count}}k",
    noContext: "Unknown",
  },
  since: {
    unknown: "Unknown",
    now: "Just now",
    minutes: "{{minutes}} min",
    hours: "{{hours}} h {{minutes}}",
    days_one: "{{count}} day",
    days_other: "{{count}} days",
  },
};
