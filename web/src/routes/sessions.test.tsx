import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { desk, hubAnswers, machinesFrame, sessionsFrame } from "@/test/hub";
import { useResumedStore } from "@/stores/resumed";
import { onAPhone } from "@/test/phone";
import { renderApp } from "@/test/render-app";
import { channel, server } from "@/test/server";

// xterm draws on a canvas and measures fonts, which jsdom cannot do.
vi.mock("@/hooks/use-terminal-stream", () => ({
  useTerminalStream: () => ({ containerRef: { current: null }, state: "open" }),
}));

beforeEach(() => {
  vi.stubGlobal("scrollTo", vi.fn());
});

afterEach(() => vi.unstubAllGlobals());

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
      summary: "Run the tests",
      input: [
        { name: "command", value: "go test" },
        { name: "description", value: "Run the tests" },
        { name: "timeout", value: "5000" },
      ],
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
  expect(within(talk).getByText("Run the tests")).toBeInTheDocument();
  expect(within(talk).getByText("go test")).toBeInTheDocument();
  expect(within(talk).getByText("timeout")).toBeInTheDocument();
  expect(talk).not.toHaveTextContent('"command"');
  expect(within(talk).getByText("Failed")).toBeInTheDocument();
  expect(within(talk).getByLabelText("Result")).toHaveTextContent("exit 1");
  expect(talk.querySelector("img")).toBeNull();
  expect(screen.getByRole("heading", { name: "bank" })).toBeInTheDocument();
  expect(screen.getByText("Working")).toBeInTheDocument();
});

it("tells a machine that is offline from a session that is closed", async () => {
  sessionAnswers((query) => (query.has("after") ? nothingNew : latest));
  renderApp("/machines/m1/sessions/a");
  expect(await screen.findByText("Working")).toBeInTheDocument();
  const hubSays = (online: boolean) =>
    channel.clients.forEach((client) => {
      client.send(machinesFrame([{ ...desk, online }]));
      client.send(sessionsFrame("m1", []));
    });

  hubSays(false);
  expect(await screen.findByText("Machine offline")).toBeInTheDocument();
  expect(screen.queryByText("Session closed")).not.toBeInTheDocument();

  hubSays(true);
  expect(await screen.findByText("Session closed")).toBeInTheDocument();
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

it("says so beside the button when the earlier messages do not come", async () => {
  sessionAnswers((query) => (query.has("after") ? nothingNew : latest));
  server.use(
    http.get("*/api/machines/m1/sessions/a/messages", ({ request }) =>
      new URL(request.url).searchParams.has("before")
        ? new HttpResponse(null, { status: 503 })
        : undefined,
    ),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  await user.click(
    await screen.findByRole("button", { name: "Earlier messages" }),
  );

  expect(
    await screen.findByText(/earlier messages could not be loaded/),
  ).toBeInTheDocument();
  expect(
    screen.queryByText("The conversation could not be refreshed."),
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
  expect(screen.getByText("Waiting for your answer")).toBeInTheDocument();
  expect(screen.queryByText(/has not written its request/)).toBeNull();
  expect(screen.getByRole("link", { name: "Answer" })).toHaveAttribute(
    "href",
    "/machines/m1/terminals/t1",
  );
});

it("answers the dialog Claude Code opens on an old conversation", async () => {
  sessionAnswers((query) => (query.has("after") ? nothingNew : latest), {
    status: "waiting",
    waitingFor: "dialog open",
    terminalId: "t1",
  });
  const sent: unknown[] = [];
  server.use(
    http.get("*/api/machines/m1/sessions/a/dialog", () =>
      HttpResponse.json({
        text: "Resume this conversation?",
        options: [
          { label: "Resume" },
          { label: "Start a new conversation", about: "Claude can look it up" },
        ],
        since: session.statusSince,
      }),
    ),
    http.post("*/api/machines/m1/sessions/a/reply", async ({ request }) => {
      sent.push(await request.json());
      return new HttpResponse(null, { status: 204 });
    }),
  );
  renderApp("/machines/m1/sessions/a");

  expect(
    await screen.findByText("Resume this conversation?"),
  ).toBeInTheDocument();
  expect(screen.queryByText("dialog open")).toBeNull();
  expect(
    screen.queryByRole("link", { name: "See the choices in the terminal" }),
  ).toBeNull();
  const second = screen.getByRole("button", {
    name: /^Start a new conversation/,
  });
  await userEvent.click(second);
  await waitFor(() =>
    expect(sent).toEqual([
      { choice: "2", since: new Date(session.statusSince).toISOString() },
    ]),
  );
  expect(second).toBeDisabled();
});

it("asks a side question apart from the conversation", async () => {
  sessionAnswers((query) => (query.has("after") ? nothingNew : latest), {
    status: "busy",
    terminalId: "t1",
  });
  const asked: unknown[] = [];
  let looks = 0;
  let exchanges: Record<string, string>[] = [];
  server.use(
    http.get("*/api/machines/m1/sessions/a/commands", () =>
      HttpResponse.json({ commands: [] }),
    ),
    http.post("*/api/machines/m1/sessions/a/aside", async ({ request }) => {
      asked.push(await request.json());
      const one = { id: "x", question: "How many?" };
      exchanges = [{ ...one, state: "answering", answer: "" }];
      return HttpResponse.json(exchanges[0]);
    }),
    http.get("*/api/machines/m1/sessions/a/aside", () => {
      if (exchanges.length > 0 && ++looks > 1)
        exchanges = [
          {
            id: "x",
            question: "How many?",
            state: "done",
            answer: "It is **42**.",
          },
        ];
      return HttpResponse.json({ exchanges });
    }),
  );
  renderApp("/machines/m1/sessions/a");

  await userEvent.type(
    await screen.findByRole("textbox", { name: /Message/ }),
    "/btw How many?{Enter}",
  );
  const panel = await screen.findByRole("dialog", { name: "Side questions" });
  expect(within(panel).getByText("How many?")).toBeInTheDocument();
  expect(
    await within(panel).findByText("42", {}, { timeout: 5_000 }),
  ).toBeInTheDocument();
  expect(asked).toEqual([{ question: "How many?" }]);

  await userEvent.click(
    within(panel).getByRole("button", { name: "Close the side questions" }),
  );
  await userEvent.click(screen.getByRole("button", { name: "Side question" }));
  expect(await screen.findByText("How many?")).toBeInTheDocument();
});

it("offers a side question on a session opened by hand", async () => {
  sessionAnswers((query) => (query.has("after") ? nothingNew : latest), {
    status: "busy",
  });
  renderApp("/machines/m1/sessions/a");

  await userEvent.click(
    await screen.findByRole("button", { name: "Side question" }),
  );
  expect(
    await screen.findByRole("dialog", { name: "Side questions" }),
  ).toBeVisible();
});

it("shows each question with its answer", async () => {
  sessionAnswers((query) =>
    query.has("after")
      ? nothingNew
      : {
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
            {
              id: "60-0",
              kind: "result",
              at,
              toolId: "1",
              text: "Your questions have been answered",
              answers: { "Which one?": "Blue, dark" },
            },
          ],
        },
  );
  renderApp("/machines/m1/sessions/a");

  expect(await screen.findByText("Blue, dark")).toBeInTheDocument();
  expect(screen.getByText("Which one?")).toBeInTheDocument();
  expect(screen.queryByText("Red")).toBeNull();
  expect(screen.queryByText(/have been answered/)).toBeNull();
});

it("answers several questions at once without the terminal", async () => {
  sessionAnswers((query) => (query.has("after") ? nothingNew : latest), {
    status: "waiting",
    waitingFor: "input needed",
  });
  const sent: unknown[] = [];
  server.use(
    http.get("*/api/machines/m1/sessions/a/questions", () =>
      HttpResponse.json({
        id: "q1",
        questions: [
          {
            question: "Which colour?",
            options: [{ label: "Red", description: "Warm" }, { label: "Blue" }],
          },
          {
            question: "Which sizes?",
            multiSelect: true,
            options: [{ label: "S" }, { label: "M" }, { label: "L" }],
          },
        ],
      }),
    ),
    http.post(
      "*/api/machines/m1/sessions/a/questions/q1",
      async ({ request }) => {
        sent.push(await request.json());
        return new HttpResponse(null, { status: 204 });
      },
    ),
  );
  renderApp("/machines/m1/sessions/a");

  const form = await screen.findByRole("form", { name: "Claude's questions" });
  const button = within(form).getByRole("button", { name: "Send the answers" });
  await userEvent.click(within(form).getByRole("button", { name: /^L/ }));
  await userEvent.click(within(form).getByRole("button", { name: /^S$/ }));
  expect(button).toBeDisabled();
  await userEvent.click(within(form).getByRole("button", { name: /^Red/ }));
  await userEvent.type(
    within(form).getByRole("textbox", { name: /Which colour/ }),
    "Green",
  );
  await userEvent.click(button);
  await waitFor(() =>
    expect(sent).toEqual([
      { answers: { "Which colour?": "Green", "Which sizes?": "S, L" } },
    ]),
  );
});

it("offers the commands while one is typed", async () => {
  sessionAnswers((query) => (query.has("after") ? nothingNew : latest), {
    status: "idle",
    terminalId: "t1",
  });
  server.use(
    http.get("*/api/machines/m1/sessions/a/commands", () =>
      HttpResponse.json({
        commands: [
          { name: "clear", description: "Start again" },
          { name: "compact", description: "Free up context" },
        ],
      }),
    ),
  );
  renderApp("/machines/m1/sessions/a");

  const field = await screen.findByRole("textbox", { name: /Message/ });
  await userEvent.type(field, "/com");
  const list = await screen.findByRole("list", { name: "Commands" });
  expect(within(list).queryByText("/clear")).toBeNull();
  await userEvent.click(
    within(list).getByRole("button", { name: /^\/compact/ }),
  );
  expect(field).toHaveValue("/compact ");
  expect(screen.queryByRole("list", { name: "Commands" })).toBeNull();
});

it("says where to read a question that is not in the conversation yet", async () => {
  sessionAnswers((query) => (query.has("after") ? nothingNew : latest), {
    status: "waiting",
    waitingFor: "input needed",
  });
  renderApp("/machines/m1/sessions/a");

  expect(
    await screen.findByText(/in the window where the session is open/),
  ).toBeInTheDocument();
});

it("tells a session without a conversation from a hub that fails", async () => {
  let status = 404;
  let tries = 0;
  hubAnswers({ sessions: { m1: [session] } });
  server.use(
    http.get("*/api/machines/m1/sessions/a/messages", () => {
      tries++;
      return new HttpResponse(null, { status });
    }),
  );
  renderApp("/machines/m1/sessions/a");

  expect(
    await screen.findByText("Nothing has been said in this session yet."),
  ).toBeInTheDocument();
  expect(
    screen.queryByRole("button", { name: "Take over" }),
  ).not.toBeInTheDocument();
  let blinked = false;
  const watch = new MutationObserver(() => {
    blinked ||= !screen.queryByText(
      "Nothing has been said in this session yet.",
    );
  });
  watch.observe(document.body, { childList: true, subtree: true });
  await waitFor(() => expect(tries).toBeGreaterThan(1), { timeout: 6000 });
  watch.disconnect();
  expect(blinked).toBe(false);
  status = 503;
  await waitFor(
    () =>
      expect(screen.getByRole("alert")).toHaveTextContent(
        "The conversation could not be refreshed.",
      ),
    { timeout: 6000 },
  );
});

const taken = {
  id: "t9",
  title: "claude-profile3 · bank",
  startedAt: at,
  exited: false,
  exitCode: 0,
};

function takeoverAnswers(answers: number[]) {
  const asked: unknown[] = [];
  server.use(
    http.post("*/api/machines/m1/sessions/a/takeover", async ({ request }) => {
      asked.push(await request.json());
      return HttpResponse.json(taken, { status: answers.shift() ?? 201 });
    }),
    http.get("*/api/machines/m1/terminals", () =>
      HttpResponse.json({ terminals: [taken] }),
    ),
  );
  return asked;
}

it("stays in the conversation of the session it took over", async () => {
  sessionAnswers(() => latest, { status: "idle" });
  let sessionsAre: (sessions: unknown[]) => void = () => {};
  server.use(
    channel.addEventListener("connection", ({ client }) => {
      sessionsAre = (sessions) => client.send(sessionsFrame("m1", sessions));
    }),
  );
  const asked = takeoverAnswers([]);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  await user.click(await screen.findByRole("button", { name: "Take over" }));
  expect(await screen.findByRole("link", { name: "Terminal" })).toHaveAttribute(
    "href",
    "/machines/m1/terminals/t9",
  );
  sessionsAre([]);
  expect(await screen.findByRole("status")).toHaveTextContent("Taking over…");
  expect(await screen.findByText(/Fix the/)).toBeInTheDocument();

  sessionsAre([{ ...session, status: "idle", terminalId: "t9" }]);
  expect(
    await screen.findByRole("textbox", { name: "Message to Claude" }),
  ).toBeInTheDocument();
  sessionsAre([]);
  await waitFor(() =>
    expect(screen.getByRole("status")).toHaveTextContent("Session closed"),
  );
  expect(asked).toEqual([{ confirmed: false }]);
});

function replyAnswers(answers: number[]) {
  const asked: unknown[] = [];
  server.use(
    http.post("*/api/machines/m1/sessions/a/reply", async ({ request }) => {
      asked.push(await request.json());
      return new HttpResponse(null, { status: answers.shift() ?? 204 });
    }),
  );
  return asked;
}

it("sends a message from the conversation, and keeps one that was refused", async () => {
  sessionAnswers(() => latest, { terminalId: "t1" });
  const asked = replyAnswers([409]);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  const box = await screen.findByRole("textbox", { name: "Message to Claude" });
  expect(screen.getByRole("button", { name: "Send" })).toBeDisabled();
  await user.type(box, "Go on{Shift>}{Enter}{/Shift}please{Enter}");
  expect(await screen.findByText(/has just moved on/)).toBeInTheDocument();
  expect(box).toHaveValue("Go on\nplease");

  await user.click(screen.getByRole("button", { name: "Send" }));
  await waitFor(() => expect(box).toHaveValue(""));
  expect(screen.queryByText(/has just moved on/)).toBeNull();
  expect(screen.getByText(/Claude reads it as soon/)).toBeInTheDocument();
  expect(asked).toEqual([{ text: "Go on\nplease" }, { text: "Go on\nplease" }]);
});

it("shows what presses most of what the session uses, and the rest on a press", async () => {
  sessionAnswers(() => latest, { terminalId: "t1" });
  const window = (used: number) => ({ used, resetsAt: "2100-01-01T10:00:00Z" });
  server.use(
    http.get("*/api/machines/m1/sessions/a/usage", () =>
      HttpResponse.json({
        profile: "main",
        model: "Opus",
        effort: "high",
        tokens: 90_000,
        window: 200_000,
        handoffAt: 100_000,
        at,
        limits: { fiveHour: window(61.6), sevenDay: window(12) },
      }),
    ),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  await user.click(
    await screen.findByRole("button", {
      name: "Context before the handoff: 90 %",
    }),
  );
  const panel = await screen.findByRole("dialog", { name: "Use" });
  expect(within(panel).getByText("90k of 100k tokens")).toBeVisible();
  expect(within(panel).getByText("62 %")).toBeVisible();
  expect(within(panel).getByText("12 %")).toBeVisible();
  expect(within(panel).getByText("Opus · high")).toBeVisible();
  expect(within(panel).getByText(/^cold/)).toBeVisible();
});

it("writes to a session opened by hand without taking it over", async () => {
  sessionAnswers(() => latest);
  const asked = replyAnswers([202, 422]);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  const box = await screen.findByRole("textbox", { name: "Message to Claude" });
  expect(screen.getByRole("button", { name: "Take over" })).toBeEnabled();
  expect(screen.getByText(/not count as your yes/)).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Interrupt" })).toBeNull();
  expect(screen.queryByRole("button", { name: /^Mode/ })).toBeNull();

  await user.type(box, "/compact now{Enter}");
  expect(screen.getByRole("alert")).toHaveTextContent("Only text goes through");
  expect(box).toHaveValue("/compact now");
  await user.clear(box);
  expect(screen.queryByRole("alert")).toBeNull();

  await user.type(box, "one{Enter}");
  expect(await screen.findByText(/not in the conversation yet/)).toBeVisible();
  await user.type(box, "two{Enter}");
  expect(await screen.findByText(/takes no messages from here/)).toBeVisible();
  expect(box).toHaveValue("two");

  await user.type(box, "{Control>}{Enter}{/Control}");
  expect(await screen.findByText(/Claude reads it as soon/)).toBeVisible();
  expect(screen.queryByRole("button", { name: "Send now" })).toBeNull();
  await user.type(box, "{Control>}{Enter}{/Control}");
  expect(asked).toEqual([{ text: "one" }, { text: "two" }, { text: "two" }]);
});

it("has no message box under a question of a session opened by hand", async () => {
  sessionAnswers(() => latest, { status: "waiting" });
  renderApp("/machines/m1/sessions/a");

  await screen.findByRole("button", { name: "Take over" });
  expect(screen.queryByRole("textbox")).toBeNull();
});

it("interrupts a session at work, once", async () => {
  sessionAnswers(() => latest, { terminalId: "t1" });
  const asked = replyAnswers([]);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  const interrupt = await screen.findByRole("button", { name: "Interrupt" });
  await user.click(interrupt);

  await waitFor(() =>
    expect(asked).toEqual([
      { choice: "interrupt", since: "2026-12-26T10:00:00.000Z" },
    ]),
  );
  expect(interrupt).toBeDisabled();
});

it("shows the mode of the session and goes to the next one", async () => {
  sessionAnswers(() => latest, { terminalId: "t1" });
  const path = "*/api/machines/m1/sessions/a/mode";
  let refused = false;
  server.use(
    http.get(path, () => HttpResponse.json({ mode: "plan" })),
    http.post(path, () =>
      refused
        ? HttpResponse.json({ error: "waits" }, { status: 409 })
        : HttpResponse.json({ mode: "auto" }),
    ),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  await user.click(
    await screen.findByRole("button", { name: "Mode: plan only" }),
  );
  const mode = await screen.findByRole("button", { name: "Mode: auto" });
  refused = true;
  await user.click(mode);
  expect(
    await screen.findByText("The mode could not be changed."),
  ).toBeInTheDocument();
});

it("sends the waiting messages at once", async () => {
  sessionAnswers(() => latest, { terminalId: "t1" });
  const asked = replyAnswers([]);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");
  const hurry = { choice: "now", since: "2026-12-26T10:00:00.000Z" };

  const box = await screen.findByRole("textbox", { name: "Message to Claude" });
  await user.type(box, "one{Enter}");
  await user.click(await screen.findByRole("button", { name: "Send now" }));
  await waitFor(() => expect(asked).toEqual([{ text: "one" }, hurry]));
  await waitFor(() =>
    expect(screen.queryByRole("button", { name: "Send now" })).toBeNull(),
  );

  await user.type(box, "two{Control>}{Enter}{/Control}");
  await waitFor(() => expect(asked.slice(2)).toEqual([{ text: "two" }, hurry]));
});

it("has no message box while the session starts", async () => {
  sessionAnswers(() => latest, { terminalId: "t1", status: "" });
  renderApp("/machines/m1/sessions/a");

  await screen.findByRole("link", { name: "Terminal" });
  expect(screen.queryByRole("textbox")).toBeNull();
});

it("makes Enter a new line on a phone", async () => {
  onAPhone();
  sessionAnswers(() => latest, { terminalId: "t1" });
  const asked = replyAnswers([]);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  const box = await screen.findByRole("textbox", { name: "Message to Claude" });
  await user.type(box, "one{Enter}two");
  expect(box).toHaveValue("one\ntwo");
  expect(asked).toEqual([]);
});

const question = {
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
};

it("answers the question it shows, and only that one", async () => {
  sessionAnswers(() => question, {
    status: "waiting",
    waitingFor: "input needed",
    terminalId: "t1",
  });
  const asked = replyAnswers([]);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  const replies = await screen.findByRole("toolbar", { name: "Quick replies" });
  expect(screen.queryByRole("textbox")).toBeNull();
  const choice = within(replies).getByRole("button", { name: "Choice 2" });
  expect(choice).toBeDisabled();
  await waitFor(() => expect(choice).toBeEnabled());
  await user.click(choice);
  await waitFor(() =>
    expect(asked).toEqual([{ choice: "2", since: "2026-12-26T10:00:00.000Z" }]),
  );
});

it("answers a question in the user's own words, after its options", async () => {
  sessionAnswers(() => question, {
    status: "waiting",
    waitingFor: "input needed",
    terminalId: "t1",
  });
  const asked = replyAnswers([409]);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  const own = await screen.findByRole("button", {
    name: "Write my own answer",
  });
  expect(screen.queryByRole("button", { name: "Choice 3" })).toBeNull();
  await waitFor(() => expect(own).toBeEnabled());
  await user.click(own);
  const box = screen.getByRole("textbox", { name: "Your own answer" });
  expect(box).toHaveFocus();
  expect(screen.getByRole("button", { name: "Send" })).toBeDisabled();
  await user.type(box, "Purple");
  await user.click(screen.getByRole("button", { name: "Send" }));

  expect(await screen.findByText(/has just moved on/)).toBeInTheDocument();
  expect(box).toHaveValue("Purple");
  await user.click(screen.getByRole("button", { name: "Send" }));
  expect(
    await screen.findByRole("button", { name: "Sending…" }),
  ).toBeDisabled();
  const answer = { text: "Purple", free: 3, since: "2026-12-26T10:00:00.000Z" };
  await waitFor(() => expect(asked).toEqual([answer, answer]));
});

it("leaves the free answer of a question with several choices to the terminal", async () => {
  const [call] = question.messages;
  const messages = [
    { ...call, questions: [{ ...call.questions[0], multiSelect: true }] },
  ];
  sessionAnswers(() => ({ ...question, messages }), {
    status: "waiting",
    waitingFor: "input needed",
    terminalId: "t1",
  });
  renderApp("/machines/m1/sessions/a");

  await screen.findByRole("button", { name: "Choice 2" });
  expect(
    screen.queryByRole("button", { name: "Write my own answer" }),
  ).toBeNull();
});

it("shows a message as soon as it is sent, until the conversation has it", async () => {
  let written = false;
  sessionAnswers(
    () =>
      written
        ? {
            ...latest,
            messages: [
              ...latest.messages,
              { id: "99-0", kind: "user", at, text: "run the tests" },
            ],
          }
        : latest,
    { terminalId: "t1" },
  );
  let answer = () => {};
  server.use(
    http.post("*/api/machines/m1/sessions/a/reply", async () => {
      await new Promise<void>((resolve) => (answer = resolve));
      return new HttpResponse(null, { status: 204 });
    }),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  const box = await screen.findByRole("textbox", { name: "Message to Claude" });
  await screen.findByRole("list", { name: "Conversation" });
  await user.type(box, "run the tests{Enter}");
  const onTheirWay = screen.getByRole("list", {
    name: "Messages on their way",
  });
  expect(onTheirWay).toHaveTextContent("Sending…run the tests");
  answer();
  await waitFor(() =>
    expect(onTheirWay).toHaveTextContent("Sentrun the tests"),
  );
  expect(onTheirWay).toBeInTheDocument();
  written = true;
});

it.each([
  ["a permission that opened after the question", "permission prompt", 1],
  ["several questions of one call", "input needed", 2],
])("leaves %s to the terminal", async (_, waitingFor, questions) => {
  const [call] = question.messages;
  const messages = [
    { ...call, questions: Array(questions).fill(call.questions[0]) },
  ];
  sessionAnswers(() => ({ ...question, messages }), {
    status: "waiting",
    waitingFor,
    terminalId: "t1",
  });
  renderApp("/machines/m1/sessions/a");

  expect((await screen.findAllByText("Which one?")).length).toBe(questions);
  expect(
    screen.getByRole("link", { name: "See the choices in the terminal" }),
  ).toBeInTheDocument();
  expect(screen.queryByRole("toolbar")).toBeNull();
});

it("holds the choices back until the conversation is read again after a new wait", async () => {
  const waits = {
    status: "waiting",
    waitingFor: "input needed",
    terminalId: "t1",
  };
  let fails = false;
  sessionAnswers(() => question, waits);
  server.use(
    http.get("*/api/machines/m1/sessions/a/messages", () =>
      fails ? new HttpResponse(null, { status: 503 }) : undefined,
    ),
  );
  let sessionsAre: (sessions: unknown[]) => void = () => {};
  server.use(
    channel.addEventListener("connection", ({ client }) => {
      sessionsAre = (sessions) => client.send(sessionsFrame("m1", sessions));
    }),
  );
  renderApp("/machines/m1/sessions/a");
  await screen.findByRole("toolbar", { name: "Quick replies" });

  fails = true;
  sessionsAre([{ ...session, ...waits, statusSince: "2026-12-26T10:05:00Z" }]);

  await waitFor(() => expect(screen.queryByRole("toolbar")).toBeNull());
  expect(screen.getByText("Which one?")).toBeInTheDocument();
});

it("does not offer to send again a message that is typed in the terminal", async () => {
  sessionAnswers(() => latest, { terminalId: "t1" });
  replyAnswers([202]);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  const box = await screen.findByRole("textbox", { name: "Message to Claude" });
  await user.type(box, "Go on{Enter}");

  expect(
    await screen.findByText(/Typed in the terminal but not sent/),
  ).toBeInTheDocument();
  expect(box).toHaveValue("");
  expect(screen.queryByText(/Claude reads it as soon/)).toBeNull();
});

it("keeps what is typed while a message is on its way, and across a visit elsewhere", async () => {
  sessionAnswers(() => latest, { terminalId: "t1" });
  let answer = () => {};
  const asked: unknown[] = [];
  server.use(
    http.post("*/api/machines/m1/sessions/a/reply", async ({ request }) => {
      asked.push(await request.json());
      await new Promise<void>((resolve) => (answer = resolve));
      return new HttpResponse(null, { status: 204 });
    }),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  const name = { name: "Message to Claude" };
  const box = await screen.findByRole("textbox", name);
  await user.type(box, "run the tests{Enter}then commit");
  expect(box).toHaveValue("then commit");
  await waitFor(() => expect(asked).toEqual([{ text: "run the tests" }]));
  answer();

  expect(screen.queryByRole("button", { name: "Back" })).toBeNull();
  await user.click(screen.getByRole("link", { name: /Régie/ }));
  await user.click(await screen.findByRole("link", { name: "bank" }));
  expect(await screen.findByRole("textbox", name)).toHaveValue("then commit");
});

it("does not send on the Enter that accepts a word in Safari", async () => {
  sessionAnswers(() => latest, { terminalId: "t1" });
  const asked = replyAnswers([]);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  const box = await screen.findByRole("textbox", { name: "Message to Claude" });
  await user.type(box, "にほん");
  fireEvent.keyDown(box, { key: "Enter", keyCode: 229 });

  expect(box).toHaveValue("にほん");
  expect(asked).toEqual([]);
});

it("tells when Claude stopped before it took over", async () => {
  sessionAnswers(() => latest, { status: "idle" });
  takeoverAnswers([]);
  server.use(
    http.get("*/api/machines/m1/terminals", () =>
      HttpResponse.json({ terminals: [{ ...taken, exited: true }] }),
    ),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  await user.click(await screen.findByRole("button", { name: "Take over" }));

  expect(await screen.findByText(/Claude stopped before/)).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Take over" })).toBeEnabled();
});

it("says nothing of a resumption once the session came, on any page", async () => {
  sessionAnswers(() => latest);
  let sessionsAre: (sessions: unknown[]) => void = () => {};
  server.use(
    channel.addEventListener("connection", ({ client }) => {
      sessionsAre = (sessions) => client.send(sessionsFrame("m1", sessions));
    }),
    http.get("*/api/machines/m1/terminals", () =>
      HttpResponse.json({ terminals: [] }),
    ),
  );
  useResumedStore.setState({ terminals: { "m1/a": "t9" } });
  const user = userEvent.setup();
  renderApp("/");

  await user.click(await screen.findByRole("link", { name: "bank" }));
  sessionsAre([]);

  expect(await screen.findByText("Session closed")).toBeVisible();
  expect(screen.queryByText(/Claude stopped before/)).toBeNull();
});

it("leads to the terminal for a permission, whose choices it cannot show", async () => {
  const [, call] = latest.messages;
  sessionAnswers(() => ({ ...latest, messages: [call] }), {
    status: "waiting",
    terminalId: "t1",
  });
  renderApp("/machines/m1/sessions/a");

  expect(
    await screen.findByRole("link", {
      name: "See the choices in the terminal",
    }),
  ).toHaveAttribute("href", "/machines/m1/terminals/t1");
  expect(screen.queryByRole("toolbar")).toBeNull();
});

it("offers no answer to a question it cannot show", async () => {
  sessionAnswers((query) => (query.has("after") ? nothingNew : latest), {
    status: "waiting",
    terminalId: "t1",
  });
  renderApp("/machines/m1/sessions/a");

  expect(
    await screen.findByText(/read it in its terminal/),
  ).toBeInTheDocument();
  expect(screen.queryByRole("toolbar")).toBeNull();
  expect(screen.queryByRole("textbox")).toBeNull();
});

it("asks twice before it cuts a session at work", async () => {
  sessionAnswers(() => latest);
  const asked = takeoverAnswers([]);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  await user.click(await screen.findByRole("button", { name: "Take over" }));
  expect(screen.getByRole("alert")).toHaveTextContent("cuts what it is doing");
  expect(asked).toEqual([]);
  await user.click(screen.getByRole("button", { name: "Confirm" }));

  expect(
    await screen.findByRole("link", { name: "Terminal" }),
  ).toBeInTheDocument();
  expect(asked).toEqual([{ confirmed: true }]);
});

it("asks twice before it drops the question of a waiting session", async () => {
  sessionAnswers(() => latest, { status: "waiting" });
  const asked = takeoverAnswers([]);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  await user.click(await screen.findByRole("button", { name: "Take over" }));

  expect(screen.getByRole("alert")).toHaveTextContent("drops its question");
  expect(asked).toEqual([]);
});

it("asks for a second press when the machine says the session is at work", async () => {
  sessionAnswers(() => latest, { status: "idle" });
  const asked = takeoverAnswers([409, 422, 409]);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  await user.click(await screen.findByRole("button", { name: "Take over" }));
  await user.click(await screen.findByRole("button", { name: "Confirm" }));

  expect(
    await screen.findByText(/Claude could not resume it/),
  ).toBeInTheDocument();
  expect(asked).toEqual([{ confirmed: false }, { confirmed: true }]);

  await user.click(screen.getByRole("button", { name: "Take over" }));
  expect(await screen.findByText(/cuts what it is doing/)).toBeInTheDocument();
  expect(screen.queryByText(/could not resume it/)).not.toBeInTheDocument();
});

it("offers no take over for a session that has a terminal", async () => {
  sessionAnswers(() => latest, { terminalId: "t1" });
  renderApp("/machines/m1/sessions/a");

  expect(
    await screen.findByRole("link", { name: "Terminal" }),
  ).toBeInTheDocument();
  expect(
    screen.queryByRole("button", { name: "Take over" }),
  ).not.toBeInTheDocument();
});

function layout(sizes: { height: number; scrollY: number }) {
  vi.spyOn(document.documentElement, "scrollHeight", "get").mockImplementation(
    () => sizes.height,
  );
  vi.stubGlobal("innerHeight", 700);
  vi.stubGlobal("scrollY", sizes.scrollY);
  fireEvent.scroll(window);
}

it("keeps the reader's place when an earlier page comes in after a tool call was opened", async () => {
  sessionAnswers((query) =>
    query.has("before")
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
  const scrollBy = vi.fn();
  vi.stubGlobal("scrollBy", scrollBy);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");
  const call = (await screen.findByText("Run the tests")).closest("details")!;

  const sizes = { height: 3000, scrollY: 100 };
  layout(sizes);
  sizes.height = 3700;
  fireEvent(call, new Event("toggle"));
  server.events.on("response:mocked", () => (sizes.height = 4200));
  await user.click(screen.getByRole("button", { name: "Earlier messages" }));

  await screen.findByText("Hello");
  expect(scrollBy).toHaveBeenCalledWith(0, 500);
  server.events.removeAllListeners();
  vi.restoreAllMocks();
});

it("stops following when a tool call opened at the end is taller than the page", async () => {
  sessionAnswers((query) => (query.has("after") ? nothingNew : latest));
  renderApp("/machines/m1/sessions/a");
  const call = (await screen.findByText("Run the tests")).closest("details")!;

  const sizes = { height: 3000, scrollY: 2300 };
  layout(sizes);
  expect(
    screen.queryByRole("button", { name: "Latest messages" }),
  ).not.toBeInTheDocument();
  sizes.height = 3700;
  fireEvent(call, new Event("toggle"));

  expect(
    await screen.findByRole("button", { name: "Latest messages" }),
  ).toBeInTheDocument();
  vi.restoreAllMocks();
});

function toolPage(...messages: object[]) {
  return {
    ...latest,
    from: 0,
    messages: messages.map((message, index) => ({
      id: `${index}-0`,
      at,
      ...message,
    })),
  };
}

it("shows what a busy session is doing, since when and with how many tokens", async () => {
  const startedAt = new Date(Date.now() - 125_000).toISOString();
  const page = toolPage(
    { kind: "user", text: "Go", at: startedAt, opensTurn: true },
    { kind: "thinking", at: startedAt, response: "r1", tokens: 1234 },
    {
      kind: "tool",
      at: startedAt,
      toolId: "1",
      tool: "Bash",
      input: [{ name: "command", value: "sleep 200" }],
      response: "r1",
      tokens: 1234,
    },
  );
  sessionAnswers((query) => (query.has("after") ? nothingNew : page), {
    statusSince: startedAt,
  });
  renderApp("/machines/m1/sessions/a");

  const work = await screen.findByRole("group", { name: "Work under way" });
  await waitFor(() => expect(work).toHaveTextContent("Bash · sleep 200"));
  expect(work).toHaveTextContent(/2m \ds/);
  expect(work).toHaveTextContent("1.2K tokens");
  expect(screen.queryByText("No result yet")).not.toBeInTheDocument();
});

it("tells how long the command runs and sends it to the background", async () => {
  const ago = (ms: number) => new Date(Date.now() - ms).toISOString();
  const page = toolPage(
    { kind: "user", text: "Go", at: ago(125_000), opensTurn: true },
    {
      kind: "tool",
      at: ago(31_000),
      toolId: "1",
      tool: "Bash",
      input: [{ name: "command", value: "sleep 200" }],
    },
  );
  sessionAnswers((query) => (query.has("after") ? nothingNew : page), {
    statusSince: ago(125_000),
    terminalId: "t1",
  });
  const sent: unknown[] = [];
  server.use(
    http.post("*/api/machines/m1/sessions/a/reply", async ({ request }) => {
      sent.push(await request.json());
      return new HttpResponse(null, { status: 204 });
    }),
  );
  renderApp("/machines/m1/sessions/a");

  const work = await screen.findByRole("group", { name: "Work under way" });
  await waitFor(() => expect(work).toHaveTextContent(/sleep 200\s*3\ds/));
  expect(work).toHaveTextContent(/Turn 2m \ds/);
  await userEvent.click(
    within(work).getByRole("button", { name: "Run in the background" }),
  );
  await waitFor(() =>
    expect(sent).toEqual([expect.objectContaining({ choice: "background" })]),
  );
});

it("ends a turn with its length and shows no work once the session is idle", async () => {
  const page = toolPage(
    { kind: "user", text: "Go", opensTurn: true },
    { kind: "assistant", text: "Done", response: "r1", tokens: 10 },
    { kind: "turnEnd", durationMs: 571_000 },
  );
  sessionAnswers((query) => (query.has("after") ? nothingNew : page), {
    status: "idle",
  });
  renderApp("/machines/m1/sessions/a");

  expect(await screen.findByText(/Worked for 9m 31s/)).toBeInTheDocument();
  expect(
    screen.queryByRole("group", { name: "Work under way" }),
  ).not.toBeInTheDocument();
});

it("shows an edit as a diff and a checklist as a list", async () => {
  const page = toolPage(
    {
      kind: "tool",
      toolId: "1",
      tool: "Edit",
      input: [
        { name: "file_path", value: "C:\\work\\bank\\src\\total.go" },
        { name: "old_string", value: "a" },
        { name: "new_string", value: "b" },
      ],
    },
    {
      kind: "result",
      toolId: "1",
      text: "The file has been updated",
      patch: [{ oldStart: 7, newStart: 7, lines: ["-sum := 0", "+sum := 1"] }],
    },
    {
      kind: "tool",
      toolId: "2",
      tool: "TodoWrite",
      todos: [
        { content: "Write the test", status: "completed" },
        { content: "Fix the sum", status: "in_progress" },
      ],
    },
  );
  sessionAnswers((query) => (query.has("after") ? nothingNew : page));
  renderApp("/machines/m1/sessions/a");

  expect(await screen.findByText("src/total.go")).toBeInTheDocument();
  expect(screen.getAllByText("sum := 0")[0].parentElement).toHaveTextContent(
    /Removed/,
  );
  expect(screen.queryByText("The file has been updated")).toBeNull();
  expect(screen.getByText("Write the test").closest("li")).toHaveTextContent(
    /Done/,
  );
  expect(screen.getByText("Fix the sum").closest("li")).toHaveTextContent(
    /In progress/,
  );
});

it("says that a checklist was refused", async () => {
  const page = toolPage(
    {
      kind: "tool",
      toolId: "1",
      tool: "TodoWrite",
      todos: [{ content: "Write the test", status: "completed" }],
    },
    { kind: "result", toolId: "1", text: "Not allowed", error: true },
  );
  sessionAnswers((query) => (query.has("after") ? nothingNew : page));
  renderApp("/machines/m1/sessions/a");

  expect(await screen.findByText("Failed")).toBeInTheDocument();
  expect(screen.getByLabelText("Result")).toHaveTextContent("Not allowed");
});

it("opens a picture that the session read", async () => {
  const page = toolPage(
    {
      kind: "tool",
      toolId: "1",
      tool: "Read",
      input: [{ name: "file_path", value: "C:\\work\\bank\\shot.png" }],
    },
    { kind: "result", toolId: "1", images: 1 },
  );
  sessionAnswers((query) => (query.has("after") ? nothingNew : page));
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  await user.click(
    await screen.findByRole("button", { name: "Open the picture" }),
  );

  const opened = await screen.findByRole("dialog");
  expect(opened.querySelector("img")).toHaveAttribute(
    "src",
    `/api/machines/m1/sessions/a/images/1-0/0?transcript=${latest.transcript}`,
  );
  await user.click(
    within(opened).getByRole("button", { name: "Close the picture" }),
  );
  await waitFor(() =>
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument(),
  );
});

it("goes from one picture of the conversation to the next", async () => {
  const page = toolPage(
    { kind: "user", text: "See", images: 2 },
    { kind: "tool", toolId: "1", tool: "Read", input: [] },
    { kind: "result", toolId: "1", images: 1 },
  );
  sessionAnswers((query) => (query.has("after") ? nothingNew : page));
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");
  const thumbnails = await screen.findAllByRole("button", {
    name: "Open the picture",
  });
  expect(thumbnails).toHaveLength(3);

  await user.click(thumbnails[1]);
  const opened = await screen.findByRole("dialog");
  const count = within(opened).getByText("2 / 3");
  const source = () => opened.querySelector("img")?.getAttribute("src");
  expect(count).toHaveTextContent("2 / 3");
  const second = source();

  const next = within(opened).getByRole("button", { name: "Next picture" });
  await user.click(next);
  expect(count).toHaveTextContent("3 / 3");
  expect(source()).not.toBe(second);
  expect(next).toHaveAttribute("aria-disabled", "true");
  await user.click(next);
  expect(count).toHaveTextContent("3 / 3");

  await user.keyboard("{ArrowLeft}");
  expect(source()).toBe(second);

  const swipe = (from: number, to: number) => {
    fireEvent.touchStart(opened, { touches: [{ clientX: from, clientY: 9 }] });
    fireEvent.touchEnd(opened, {
      changedTouches: [{ clientX: to, clientY: 9 }],
    });
  };
  swipe(100, 250);
  expect(count).toHaveTextContent("1 / 3");
  swipe(250, 230);
  expect(count).toHaveTextContent("1 / 3");
  swipe(250, 100);
  expect(count).toHaveTextContent("2 / 3");

  const zoom = within(opened).getByLabelText("Zoom");
  const less = within(opened).getByRole("button", { name: "Zoom out" });
  expect(less).toHaveAttribute("aria-disabled", "true");
  await user.click(within(opened).getByRole("button", { name: "Zoom in" }));
  expect(zoom).toHaveTextContent("150 %");
  swipe(250, 100);
  expect(count).toHaveTextContent("2 / 3");
  await user.keyboard("{ArrowRight}");
  expect(count).toHaveTextContent("3 / 3");
  expect(zoom).toHaveTextContent("100 %");
});

it("changes its word while no tool runs", async () => {
  const startedAt = new Date(Date.now() - 6_500).toISOString();
  const page = toolPage({
    kind: "user",
    text: "Go",
    at: startedAt,
    opensTurn: true,
  });
  sessionAnswers((query) => (query.has("after") ? nothingNew : page), {
    statusSince: startedAt,
  });
  renderApp("/machines/m1/sessions/a");

  const work = await screen.findByRole("group", { name: "Work under way" });
  await waitFor(() => expect(work).toHaveTextContent("Simmering…"));
});

it("shows all of a shortened output on request", async () => {
  const page = toolPage(
    {
      kind: "tool",
      toolId: "1",
      tool: "Bash",
      input: [{ name: "command", value: "go test" }],
    },
    { kind: "result", toolId: "1", text: "first line", cut: true },
  );
  const result = page.messages[1];
  sessionAnswers((query) => (query.has("after") ? nothingNew : page));
  let answers = false;
  server.use(
    http.get(
      `*/api/machines/m1/sessions/a/messages/${result.id}`,
      ({ request }) =>
        answers && new URL(request.url).searchParams.get("transcript") === "t"
          ? HttpResponse.json({
              ...result,
              text: "first line\nlast line",
              cut: false,
              whole: true,
            })
          : HttpResponse.json({ error: "gone" }, { status: 404 }),
    ),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  const output = await screen.findByLabelText("Result");
  await user.click(within(output).getByRole("button", { name: "Show all" }));
  expect(await within(output).findByRole("alert")).toBeInTheDocument();

  answers = true;
  await user.click(within(output).getByRole("button", { name: "Show all" }));
  await waitFor(() => expect(output).toHaveTextContent("last line"));
  expect(
    within(output).queryByRole("button", { name: "Show all" }),
  ).not.toBeInTheDocument();
});

it("keeps the reader's place when a text at the end is shown whole", async () => {
  const page = toolPage({ kind: "assistant", text: "The start", cut: true });
  sessionAnswers((query) => (query.has("after") ? nothingNew : page));
  const sizes = { height: 3000, scrollY: 2300 };
  server.use(
    http.get("*/api/machines/m1/sessions/a/messages/0-0", () => {
      sizes.height = 9000;
      return HttpResponse.json({
        ...page.messages[0],
        text: "The start and the end",
        cut: false,
        whole: true,
      });
    }),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");
  const more = await screen.findByRole("button", { name: "Show all" });
  layout(sizes);
  vi.mocked(window.scrollTo).mockClear();

  await user.click(more);

  expect(await screen.findByText("The start and the end")).toBeInTheDocument();
  expect(window.scrollTo).not.toHaveBeenCalled();
  expect(
    screen.getByRole("button", { name: "Latest messages" }),
  ).toBeInTheDocument();
  vi.restoreAllMocks();
});

it("stays at the end when a font arrives late", async () => {
  sessionAnswers((query) => (query.has("after") ? nothingNew : latest));
  renderApp("/machines/m1/sessions/a");
  await screen.findByRole("textbox", { name: "Message to Claude" });
  layout({ height: 3024, scrollY: 2300 });
  vi.mocked(window.scrollTo).mockClear();

  document.fonts.dispatchEvent(new Event("loadingdone"));

  expect(window.scrollTo).toHaveBeenCalledWith(0, 3024);
  vi.restoreAllMocks();
});

it("offers to load again a picture that did not come", async () => {
  const page = toolPage({ kind: "user", text: "See", images: 1 });
  sessionAnswers((query) => (query.has("after") ? nothingNew : page));
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");
  const thumbnail = await screen.findByRole("button", {
    name: "Open the picture",
  });

  fireEvent.error(thumbnail.querySelector("img")!);
  await user.click(screen.getByRole("button", { name: "Reload the picture" }));

  expect(
    screen.getByRole("button", { name: "Open the picture" }),
  ).toBeInTheDocument();
});

it("offers the rest of an input whose changes are not drawn", async () => {
  const patch = [{ oldStart: 1, newStart: 1, lines: ["+a"] }];
  const page = toolPage(
    {
      kind: "tool",
      toolId: "1",
      tool: "MultiEdit",
      input: [{ name: "edits", value: "- a" }],
      cut: true,
    },
    { kind: "result", toolId: "1", text: "done", patch },
    {
      kind: "tool",
      toolId: "2",
      tool: "Edit",
      input: [{ name: "old_string", value: "b" }],
      cut: true,
    },
    { kind: "result", toolId: "2", text: "done", patch },
  );
  sessionAnswers((query) => (query.has("after") ? nothingNew : page));
  renderApp("/machines/m1/sessions/a");

  expect(
    await screen.findAllByRole("button", { name: "Show all" }),
  ).toHaveLength(1);
});

it("opens at its end a conversation that was already read", async () => {
  sessionAnswers((query) => (query.has("after") ? nothingNew : latest));
  const user = userEvent.setup();
  renderApp("/");
  await user.click(await screen.findByRole("link", { name: "bank" }));
  await screen.findByText("Fix the **total**");
  expect(screen.queryByRole("button", { name: "Back" })).toBeNull();
  await user.click(screen.getByRole("link", { name: /Régie/ }));
  const link = await screen.findByRole("link", { name: "bank" });
  layout({ height: 3000, scrollY: 0 });
  vi.mocked(window.scrollTo).mockClear();

  await user.click(link);

  await screen.findByText("Fix the **total**");
  await waitFor(() =>
    expect(vi.mocked(window.scrollTo).mock.lastCall).toEqual([0, 3000]),
  );
  vi.restoreAllMocks();
});

it("copies a command, a result and a block of code as they are, and says when only a part is shown", async () => {
  const [, command, result] = latest.messages;
  const page = {
    ...latest,
    messages: [
      command,
      { ...result, text: "the first lines", cut: true },
      {
        id: "80-0",
        kind: "assistant",
        at,
        text: "Run this:\n\n```sh\ncd web\npnpm test\n```",
      },
    ],
  };
  sessionAnswers((query) => (query.has("after") ? nothingNew : page));
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  const talk = await screen.findByRole("list", { name: "Conversation" });
  await user.click(await within(talk).findByText("Run the tests"));
  const [ofCommand, ofCode] = within(talk).getAllByRole("button", {
    name: "Copy",
  });
  await user.click(ofCommand);
  expect(await navigator.clipboard.readText()).toBe("go test");
  await user.click(ofCode);
  expect(await navigator.clipboard.readText()).toBe("cd web\npnpm test");
  await user.click(
    within(talk).getByRole("button", { name: "Copy the part shown" }),
  );
  expect(await navigator.clipboard.readText()).toBe("the first lines");
  expect(within(talk).getByText("Part shown copied.")).toBeVisible();
});

it("says that a text could not be copied", async () => {
  sessionAnswers((query) => (query.has("after") ? nothingNew : latest));
  const user = userEvent.setup();
  vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(new Error("no"));
  renderApp("/machines/m1/sessions/a");
  await user.click(await screen.findByText("Run the tests"));
  await user.click(screen.getAllByRole("button", { name: "Copy" })[0]);
  expect(await screen.findByText(/Could not copy/)).toBeVisible();
});
