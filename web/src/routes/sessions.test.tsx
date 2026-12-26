import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { beforeEach, expect, it, vi } from "vitest";
import { hubAnswers } from "@/test/hub";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";

beforeEach(() => {
  vi.stubGlobal("scrollTo", vi.fn());
});

const session = {
  profile: "claude-profile3",
  pid: 100,
  id: "a",
  name: "bank",
  cwd: "C:\\work\\bank",
  status: "busy",
  startedAt: "2026-12-26T10:00:00Z",
  statusSince: "2026-12-26T10:00:00Z",
  contextTokens: 1000,
};

const at = "2026-12-26T10:00:00Z";

const latest = {
  transcript: "t",
  from: 50,
  to: 100,
  reset: false,
  messages: [
    { id: "50-0", kind: "user", at, text: "Fix the **total**" },
    {
      id: "60-0",
      kind: "tool",
      at,
      toolId: "1",
      tool: "Bash",
      summary: "go test",
      text: '{ "command": "go test" }',
    },
    {
      id: "70-0",
      kind: "result",
      at,
      toolId: "1",
      text: "exit 1",
      error: true,
    },
    {
      id: "80-0",
      kind: "assistant",
      at,
      text: "It is **done**.\n\n![spy](https://elsewhere.example/a.png)",
    },
  ],
};

const nothingNew = { ...latest, from: 100, messages: [] };

function sessionAnswers(
  pages: (query: URLSearchParams) => unknown,
  overrides = {},
) {
  hubAnswers({ sessions: { m1: [{ ...session, ...overrides }] } });
  server.use(
    http.get("*/api/machines/m1/sessions/a/messages", ({ request }) =>
      HttpResponse.json(pages(new URL(request.url).searchParams) as object),
    ),
  );
}

it("opens the conversation of a session from the list", async () => {
  sessionAnswers((query) => (query.has("after") ? nothingNew : latest));
  const user = userEvent.setup();
  renderApp("/");

  await user.click(await screen.findByRole("link", { name: "bank" }));

  const talk = await screen.findByRole("list", { name: "Conversation" });
  expect(within(talk).getByText("Fix the **total**")).toBeInTheDocument();
  expect(within(talk).getByText("done").tagName).toBe("STRONG");
  expect(within(talk).getByText("go test")).toBeInTheDocument();
  expect(within(talk).getByText("Failed")).toBeInTheDocument();
  expect(within(talk).getByLabelText("Result")).toHaveTextContent("exit 1");
  expect(talk.querySelector("img")).toBeNull();
  expect(screen.getByRole("heading", { name: "bank" })).toBeInTheDocument();
  expect(screen.getByText("Working")).toBeInTheDocument();
});

it("adds what is said while the page is open", async () => {
  sessionAnswers((query) =>
    query.get("after") === "100"
      ? {
          ...latest,
          from: 100,
          to: 120,
          messages: [{ id: "100-0", kind: "assistant", at, text: "And more" }],
        }
      : query.has("after")
        ? { ...nothingNew, from: 120, to: 120 }
        : latest,
  );
  renderApp("/machines/m1/sessions/a");

  expect(await screen.findByText("Fix the **total**")).toBeInTheDocument();
  expect(
    await screen.findByText("And more", undefined, { timeout: 6000 }),
  ).toBeInTheDocument();
  expect(screen.getByText("Fix the **total**")).toBeInTheDocument();
});

it("loads the earlier messages on request", async () => {
  sessionAnswers((query) =>
    query.get("before") === "50"
      ? {
          ...latest,
          from: 0,
          to: 50,
          messages: [{ id: "0-0", kind: "user", at, text: "Hello" }],
        }
      : query.has("after")
        ? nothingNew
        : latest,
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  await user.click(
    await screen.findByRole("button", { name: "Earlier messages" }),
  );

  expect(await screen.findByText("Hello")).toBeInTheDocument();
  expect(
    screen.queryByRole("button", { name: "Earlier messages" }),
  ).not.toBeInTheDocument();
});

it("shows the question a session waits on, and leads to its terminal", async () => {
  sessionAnswers(
    () => ({
      ...latest,
      messages: [
        {
          id: "50-0",
          kind: "tool",
          at,
          toolId: "1",
          tool: "AskUserQuestion",
          questions: [{ question: "Which one?", options: ["Red", "Blue"] }],
        },
      ],
    }),
    { status: "waiting", waitingFor: "input needed", terminalId: "t1" },
  );
  renderApp("/machines/m1/sessions/a");

  expect(await screen.findByText("Which one?")).toBeInTheDocument();
  expect(screen.getByText("Blue")).toBeInTheDocument();
  expect(screen.getByText("input needed")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Answer" })).toHaveAttribute(
    "href",
    "/machines/m1/terminals/t1",
  );
});

it("tells a session without a conversation from a hub that fails", async () => {
  let status = 404;
  hubAnswers({ sessions: { m1: [session] } });
  server.use(
    http.get(
      "*/api/machines/m1/sessions/a/messages",
      () => new HttpResponse(null, { status }),
    ),
  );
  renderApp("/machines/m1/sessions/a");

  expect(
    await screen.findByText("Nothing has been said in this session yet."),
  ).toBeInTheDocument();
  status = 503;
  await waitFor(
    () =>
      expect(screen.getByRole("alert")).toHaveTextContent(
        "The conversation could not be refreshed.",
      ),
    { timeout: 6000 },
  );
});
