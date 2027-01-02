import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { afterEach, beforeAll, beforeEach, expect, it, vi } from "vitest";
import { hubAnswers } from "@/test/hub";
import { onADesk } from "@/test/phone";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";

const at = "2026-12-26T10:00:00Z";
const counts = {
  id: "a1",
  description: "Count the tests",
  type: "Explore",
  startedAt: at,
};
const ended = { ...counts, id: "a2", description: "Read the rules" };
const page = "/machines/m1/subagents/s.a1";

function answers(overrides: Record<string, unknown> = {}, status = 204) {
  hubAnswers({
    sessions: {
      m1: [
        {
          profile: "claude",
          pid: 100,
          id: "s",
          name: "bank",
          cwd: "C:\\work\\bank",
          status: "busy",
          startedAt: at,
          statusSince: at,
          contextTokens: 1000,
          terminalId: "t1",
          subagents: [counts],
          ...overrides,
        },
      ],
    },
  });
  const said: unknown[] = [];
  server.use(
    http.get("*/api/machines/m1/sessions/s/subagents", () =>
      HttpResponse.json({
        subagents: [
          { ...counts, state: "running", lastAt: at },
          { ...ended, state: "finished", lastAt: at },
        ],
      }),
    ),
    http.get("*/api/machines/m1/sessions/s/messages", ({ request }) => {
      const of = new URL(request.url).searchParams.get("subagent");
      const messages = of
        ? [
            { id: "1-0", kind: "peer", at, text: "count them" },
            { id: "2-0", kind: "assistant", at, text: `I am ${of}` },
          ]
        : [{ id: "1-0", kind: "assistant", at, text: "I am the session" }];
      return HttpResponse.json({
        transcript: of ?? "main",
        from: 0,
        to: 10,
        reset: false,
        messages,
      });
    }),
    http.post("*/api/machines/m1/sessions/s/reply", async ({ request }) => {
      said.push(await request.json());
      return new HttpResponse(null, { status: said.length > 1 ? 409 : status });
    }),
  );
  return said;
}

beforeAll(() => import("@/components/desk/desk-layout"));
beforeEach(() => vi.stubGlobal("scrollTo", vi.fn()));
afterEach(() => vi.unstubAllGlobals());

it("opens a running subagent from under its session", async () => {
  answers();
  const user = userEvent.setup();
  renderApp("/");
  const list = await screen.findByRole("list", { name: "Subagents" });
  await user.click(within(list).getByRole("link", { name: "Count the tests" }));

  expect(await screen.findByText("I am a1")).toBeInTheDocument();
  expect(
    screen.getByRole("heading", { name: "Count the tests" }),
  ).toBeInTheDocument();
  expect(screen.getByText("Working")).toBeInTheDocument();
  expect(screen.getByText("Message from the session")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Session" })).toBeInTheDocument();
});

it("lists every subagent in the page of the session", async () => {
  answers();
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/s");
  await user.click(await screen.findByText("1 at work"));
  expect(screen.getByRole("link", { name: /Count the tests/ })).toHaveAttribute(
    "href",
    page,
  );
  expect(
    screen.getByRole("link", { name: /Read the rules/ }),
  ).toHaveTextContent("Finished");
});

it("writes to a subagent, and says when it could not", async () => {
  const said = answers();
  const user = userEvent.setup();
  renderApp(page);
  const field = await screen.findByLabelText("Message to this subagent");
  expect(screen.queryByText(/passes your message on/)).not.toBeInTheDocument();
  await user.type(field, "faster{Enter}");
  await waitFor(() =>
    expect(said).toEqual([{ text: "faster", subagent: "a1" }]),
  );
  expect(await screen.findByText(/· Sent/)).toBeInTheDocument();

  await user.type(field, "slower{Enter}");
  expect(await screen.findByRole("alert")).toHaveTextContent(/Not sent/);
  expect(field).toHaveValue("slower");
});

it("says that the session passes the message on without a terminal", async () => {
  answers({ terminalId: undefined });
  renderApp(page);
  expect(await screen.findByText(/passes your message on/)).toBeInTheDocument();
});

it("does not speak of a terminal that the session does not have", async () => {
  answers({ terminalId: undefined }, 202);
  const user = userEvent.setup();
  renderApp(page);
  await user.type(
    await screen.findByLabelText("Message to this subagent"),
    "faster{Enter}",
  );
  expect(await screen.findByRole("alert")).toHaveTextContent(
    /not in the conversation yet/,
  );
});

it("keeps what the agent said of a subagent once the session is gone", async () => {
  answers({ id: "other" });
  renderApp(page);
  expect(await screen.findByText("Working")).toBeInTheDocument();
  expect(screen.queryByText("Finished")).not.toBeInTheDocument();
});

it("leads to the session that waits for an answer", async () => {
  answers({ status: "waiting", waitingFor: "permission prompt" });
  renderApp(page);
  expect(
    await screen.findByRole("link", { name: /waits for your answer/ }),
  ).toHaveAttribute("href", "/machines/m1/sessions/s");
  expect(
    screen.queryByLabelText("Message to this subagent"),
  ).not.toBeInTheDocument();
});

it("has a tab and a row of its own on a wide screen", async () => {
  onADesk();
  answers();
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/s");
  const column = await screen.findByRole("navigation", {
    name: "Sessions and tools",
  });
  await user.click(
    within(column).getByRole("link", { name: "Count the tests" }),
  );
  expect(
    await screen.findByRole("tab", { name: /Count the tests/ }),
  ).toBeInTheDocument();
  expect(await screen.findByText("I am a1")).toBeInTheDocument();
});
