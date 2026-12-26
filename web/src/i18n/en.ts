import type { fr } from "./fr";

export const en: typeof fr = {
  app: {
    name: "Régie",
    connected: "Connected",
    disconnected: "Agent unreachable",
    language: {
      fr: "Switch to French",
      en: "Switch to English",
    },
  },
  theme: {
    change: "Change the theme",
    system: "Auto",
    light: "Light",
    dark: "Dark",
  },
  sessions: {
    title: "Sessions",
    subtitle_one: "{{count}} open session",
    subtitle_other: "{{count}} open sessions",
    loading: "Loading sessions…",
    error: "Cannot reach the agent on this machine.",
    retry: "Try again",
    empty: "No Claude session is open on this machine.",
    groups: {
      waiting: "Your turn",
      active: "Working",
      idle: "Idle",
    },
    fields: {
      profile: "Profile",
      since: "Since",
      context: "Context",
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
  terminals: {
    title: "Terminals",
    one: "Terminal",
    new: "New terminal",
    what: "What to open",
    sentence: { open: "Open", in: "in" },
    shell: "A shell",
    claude: "Claude ({{profile}})",
    folder: "Folder",
    folderHint: "Home folder by default",
    open: "Open",
    close: "Close",
    back: "Back",
    exited: "Exited (code {{code}})",
    missing: "This terminal no longer exists.",
    state: {
      connecting: "Connecting…",
      open: "Connected",
      reconnecting: "Reconnecting…",
    },
    failure: {
      folder: "This folder does not exist on this machine.",
      agent: "The agent could not open the terminal.",
    },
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
