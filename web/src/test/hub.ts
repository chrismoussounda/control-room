import { HttpResponse, http } from "msw";
import { channel, server } from "./server";

export const desk = {
  id: "m1",
  name: "desk",
  online: true,
  createdAt: "2026-12-01T10:00:00Z",
  lastSeenAt: null as string | null,
};

export const laptop = { ...desk, id: "m2", name: "laptop" };

type PerMachine = Record<string, unknown[]>;

export function machinesFrame(machines: unknown[]) {
  return JSON.stringify({ type: "machines", machines });
}

export function sessionsFrame(machine: string, sessions: unknown[]) {
  return JSON.stringify({ type: "sessions", machine, sessions });
}

export function hubAnswers({
  machines = [desk],
  sessions = {},
  profiles = {},
  terminals = {},
  loads = {},
  jobs = {},
  approvals = {},
  spaces = {},
}: {
  machines?: (typeof desk)[];
  sessions?: PerMachine;
  profiles?: PerMachine;
  terminals?: PerMachine;
  loads?: Record<string, unknown>;
  jobs?: PerMachine;
  approvals?: PerMachine;
  spaces?: PerMachine;
} = {}) {
  server.use(
    http.get("*/api/machines", () => HttpResponse.json({ machines })),
    http.get("*/api/machines/:machine/profiles", ({ params }) =>
      HttpResponse.json({ profiles: profiles[String(params.machine)] ?? [] }),
    ),
    http.get("*/api/machines/:machine/browser", ({ params }) =>
      HttpResponse.json({ spaces: spaces[String(params.machine)] ?? [] }),
    ),
    http.get(
      "*/api/machines/:machine/sessions/:session/questions",
      () => new HttpResponse(null, { status: 404 }),
    ),
    http.get(
      "*/api/machines/:machine/sessions/:session/usage",
      () => new HttpResponse(null, { status: 404 }),
    ),
    http.get("*/api/machines/:machine/sessions/:session/subagents", () =>
      HttpResponse.json({ subagents: [] }),
    ),
    http.get("*/api/machines/:machine/sessions/:session/aside", () =>
      HttpResponse.json({ exchanges: [] }),
    ),
    http.get("*/api/machines/:machine/sessions/:session/mode", () =>
      HttpResponse.json({ mode: "" }),
    ),
    // An agent too old to measure its machine does not know the route.
    http.get("*/api/machines/:machine/load", ({ params }) => {
      const load = loads[String(params.machine)];
      return load
        ? HttpResponse.json(load)
        : new HttpResponse(null, { status: 404 });
    }),
    http.get("*/api/machines/:machine/turns", ({ params }) =>
      HttpResponse.json({ jobs: jobs[String(params.machine)] ?? [] }),
    ),
    http.get("*/api/machines/:machine/approvals", ({ params }) =>
      HttpResponse.json({
        approvals: approvals[String(params.machine)] ?? [],
      }),
    ),
    http.get("*/api/machines/:machine/busy", () =>
      HttpResponse.json({ busy: false }),
    ),
    http.get("*/api/machines/:machine/absence", () =>
      HttpResponse.json({ entries: [] }),
    ),
    http.get("*/api/machines/:machine/terminals", ({ params }) =>
      HttpResponse.json({
        terminals: terminals[String(params.machine)] ?? [],
      }),
    ),
  );
  server.use(
    channel.addEventListener("connection", ({ client }) => {
      client.send(machinesFrame(machines));
      for (const machine of machines)
        client.send(sessionsFrame(machine.id, sessions[machine.id] ?? []));
    }),
  );
}
