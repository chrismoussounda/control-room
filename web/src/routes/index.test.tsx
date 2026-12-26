import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { expect, it } from "vitest";
import { renderApp } from "@/test/render-app";
import { server, sessionsStream } from "@/test/server";

const minutesAgo = (minutes: number) =>
  new Date(Date.now() - minutes * 60_000).toISOString();

function session(overrides: Record<string, unknown>) {
  return {
    profile: "claude-profile3",
    pid: 100,
    id: "a",
    name: "bank",
    cwd: "C:\\Users\\me\\projects\\bank",
    status: "busy",
    startedAt: minutesAgo(300),
    statusSince: minutesAgo(12),
    contextTokens: 176709,
    ...overrides,
  };
}

function agentAnswers(sessions: unknown[]) {
  server.use(
    http.get("*/api/sessions", () => HttpResponse.json({ sessions })),
    http.get("*/api/profiles", () => HttpResponse.json({ profiles: [] })),
    http.get("*/api/terminals", () => HttpResponse.json({ terminals: [] })),
  );
}

it("lists the sessions, the ones waiting for the user first", async () => {
  agentAnswers([
    session({}),
    session({
      id: "b",
      pid: 200,
      name: "shop",
      profile: "claude-profile4",
      cwd: "/work/storefront",
      status: "waiting",
      waitingFor: "input needed",
      statusSince: minutesAgo(3),
      contextTokens: 0,
    }),
  ]);

  renderApp("/");

  const yours = await screen.findByRole("region", { name: "Your turn" });
  const working = screen.getByRole("region", { name: "Working" });
  expect(
    yours.compareDocumentPosition(working) & Node.DOCUMENT_POSITION_FOLLOWING,
  ).toBeTruthy();
  const [waiting] = within(yours).getAllByRole("listitem");
  for (const text of [
    "shop",
    "input needed",
    "Profile claude-profile4",
    "storefront",
    "Since 3 min",
    "Context Unknown",
  ])
    expect(waiting).toHaveTextContent(text);
  const [busy] = within(working).getAllByRole("listitem");
  for (const text of [
    "bank",
    "Working",
    "Profile claude-profile3",
    "Since 12 min",
    "Context 177k",
  ])
    expect(busy).toHaveTextContent(text);
  expect(
    screen.queryByRole("region", { name: "Idle" }),
  ).not.toBeInTheDocument();
  expect(screen.getByText("2 open sessions")).toBeInTheDocument();
  expect(screen.getByText("Connected")).toBeInTheDocument();
});

it("says so when no session is open", async () => {
  agentAnswers([]);

  renderApp("/");

  expect(
    await screen.findByText("No Claude session is open on this machine."),
  ).toBeInTheDocument();
  expect(document.title).toBe("Régie");
  expect(
    screen.queryByRole("region", { name: "Idle" }),
  ).not.toBeInTheDocument();
});

it("reports an unreachable agent and retries on demand", async () => {
  server.use(
    http.get("*/api/sessions", () => new HttpResponse(null, { status: 500 })),
  );

  renderApp("/");

  expect(await screen.findByRole("alert")).toHaveTextContent(
    "Cannot reach the agent on this machine.",
  );
  expect(screen.getByText("Agent unreachable")).toBeInTheDocument();
  expect(document.title).toBe("Régie");

  agentAnswers([session({})]);
  await userEvent.click(screen.getByRole("button", { name: "Try again" }));

  expect(
    await screen.findByRole("region", { name: "Working" }),
  ).toBeInTheDocument();
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();
});

it("shows the list the agent pushes, without waiting for the next poll", async () => {
  agentAnswers([session({})]);
  server.use(
    sessionsStream.addEventListener("connection", ({ client }) => {
      client.send(
        JSON.stringify({
          sessions: [session({ name: "pushed", status: "waiting" })],
        }),
      );
    }),
  );

  renderApp("/");

  const yours = await screen.findByRole("region", { name: "Your turn" });
  expect(within(yours).getByText("pushed")).toBeInTheDocument();
  expect(document.title).toBe("(1) Régie");
  expect(within(yours).getByText("Waiting for you")).toBeInTheDocument();
});
