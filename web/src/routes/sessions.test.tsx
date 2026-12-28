import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { beforeEach, expect, it, vi } from "vitest";
import { hubAnswers } from "@/test/hub";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";

// xterm draws on a canvas and measures fonts, which jsdom cannot do.
vi.mock("@/hooks/use-terminal-stream", () => ({
  useTerminalStream: () => ({ containerRef: { current: null }, state: "open" }),
}));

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
  expect(screen.getByText("input needed")).toBeInTheDocument();
  expect(screen.queryByText(/has not written its request/)).toBeNull();
  expect(screen.getByRole("link", { name: "Answer" })).toHaveAttribute(
    "href",
    "/machines/m1/terminals/t1",
  );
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

it("takes over an idle session at once and shows its terminal", async () => {
  sessionAnswers(() => latest, { status: "idle" });
  const asked = takeoverAnswers([]);
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  await user.click(await screen.findByRole("button", { name: "Take over" }));

  expect(
    await screen.findByRole("heading", { name: taken.title }),
  ).toBeInTheDocument();
  expect(asked).toEqual([{ confirmed: false }]);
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
    await screen.findByRole("heading", { name: taken.title }),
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
  await user.click(screen.getByRole("link", { name: "Back" }));
  const link = await screen.findByRole("link", { name: "bank" });
  layout({ height: 3000, scrollY: 0 });
  vi.mocked(window.scrollTo).mockClear();

  await user.click(link);

  await screen.findByText("Fix the **total**");
  expect(window.scrollTo).toHaveBeenCalledWith(0, 3000);
  vi.restoreAllMocks();
});
