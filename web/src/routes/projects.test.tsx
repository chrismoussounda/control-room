import type { QueryClient } from "@tanstack/react-query";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { expect, it } from "vitest";
import { desk, hubAnswers, laptop, sessionsFrame } from "@/test/hub";
import { terminalsApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import { renderApp } from "@/test/render-app";
import { channel, server } from "@/test/server";

const minutesAgo = (minutes: number) =>
  new Date(Date.now() - minutes * 60_000).toISOString();

const shop = {
  name: "shop",
  folder: "C:\\work\\shop",
  handoff: "backups/HANDOFF-2.md",
  handoffAt: minutesAgo(10),
  repositories: [
    { folder: "web", name: "acme/shop", branch: "feat/pay", unpushed: 2 },
    { folder: "api", name: "acme/api" },
  ],
};
const notes = {
  ...shop,
  name: "notes",
  folder: "C:\\work\\notes",
  handoffAt: minutesAgo(5),
  repositories: [],
};
const pay = {
  repository: "acme/shop",
  number: 7,
  title: "feat: pay",
  url: "https://example.com/7",
  checks: "failed",
};

function projectsAnswer({
  projects = { m1: [shop, notes] } as Record<string, unknown[]>,
  pulls = [pay, { ...pay, repository: "acme/other", number: 8 }],
  past = [] as unknown[],
  handoff = {
    file: "backups/HANDOFF-2.md",
    at: minutesAgo(10),
    current: { title: "Open now", text: "1. **pay**" },
    whole: "# Shop\n\n## Open now\n\n1. **pay**\n\n## Rules\n\nnever on Friday",
  },
} = {}) {
  server.use(
    http.get("*/api/machines/:machine/projects", ({ params }) => {
      const list = projects[String(params.machine)];
      return list
        ? HttpResponse.json({ projects: list })
        : new HttpResponse(null, { status: 404 });
    }),
    http.get("*/api/machines/:machine/pulls", () =>
      HttpResponse.json({ pulls }),
    ),
    http.get("*/api/machines/m1/projects/shop/handoff", () =>
      HttpResponse.json(handoff),
    ),
    http.get("*/api/machines/:machine/projects/:project/conversations", () =>
      HttpResponse.json({ conversations: past }),
    ),
  );
}

const session = {
  profile: "main",
  pid: 1,
  contextTokens: 0,
  id: "s1",
  name: "Pay by card",
  cwd: "C:\\work\\shop\\web",
  status: "busy",
  statusSince: minutesAgo(1),
  startedAt: minutesAgo(20),
};

it("shows where each project stands, the last one worked on first", async () => {
  hubAnswers({ sessions: { m1: [session] } });
  projectsAnswer();
  renderApp("/projects");

  const list = await screen.findByRole("list", { name: "Projects" });
  const names = within(list)
    .getAllByRole("link")
    .map((link) => link.textContent);
  expect(names).toEqual(["notes", "shop"]);
  expect(await within(list).findByText("1 open session")).toBeVisible();
  expect(await within(list).findByText("1 pull request")).toBeVisible();
  expect(within(list).getByText("checks failed")).toBeVisible();
  expect(within(list).getByText("feat/pay")).toBeVisible();
  expect(within(list).getByText("2 commits not pushed")).toBeVisible();
  expect(within(list).getByText("no branch")).toBeVisible();
});

it("opens a project on what is left to do, then on the rest of the handoff", async () => {
  hubAnswers();
  projectsAnswer();
  const user = userEvent.setup();
  renderApp("/projects");

  await user.click(await screen.findByRole("link", { name: "shop" }));
  expect(await screen.findByText("pay", { selector: "strong" })).toBeVisible();
  expect(screen.getByRole("heading", { name: "Open now" })).toBeVisible();
  expect(screen.getByText(/backups\/HANDOFF-2\.md · 10 min/)).toBeVisible();
  expect(screen.queryByText("never on Friday")).not.toBeInTheDocument();
  const pulls = await screen.findByRole("list", { name: "Pull requests" });
  expect(within(pulls).getAllByRole("link")).toHaveLength(1);
  expect(within(pulls).getByRole("link")).toHaveAttribute("href", pay.url);

  await user.click(screen.getByText("Rules"));
  expect(screen.getByText("never on Friday")).toBeVisible();

  await user.type(
    screen.getByRole("searchbox", { name: "Search the handoff" }),
    "friday",
  );
  expect(await screen.findByText("1 part found")).toBeVisible();
  await user.clear(screen.getByRole("searchbox"));
  expect(screen.queryByRole("button", { name: "Back" })).toBeNull();
  await user.click(screen.getByRole("link", { name: "Projects" }));
  expect(await screen.findByRole("link", { name: "shop" })).toBeVisible();
});

it("lists a project of two machines once and switches between them", async () => {
  hubAnswers({
    machines: [desk, { ...laptop, online: true }],
    sessions: { m1: [session] },
  });
  projectsAnswer({
    projects: {
      m1: [shop],
      [laptop.id]: [{ ...shop, handoffAt: minutesAgo(3) }],
    },
  });
  server.use(
    http.get(`*/api/machines/${laptop.id}/projects/shop/handoff`, () =>
      HttpResponse.json({
        file: "HANDOFF.md",
        at: minutesAgo(3),
        current: { title: "Open now", text: "refund" },
        whole: "## Open now\n\nrefund",
      }),
    ),
  );
  const user = userEvent.setup();
  renderApp("/projects");

  await user.click(await screen.findByRole("link", { name: "shop" }));
  expect(await screen.findByText("refund")).toBeVisible();
  expect(
    await screen.findByRole("link", { name: /Pay by card/ }),
  ).toHaveAttribute("href", "/machines/m1/sessions/s1");
  const places = screen.getByRole("navigation", {
    name: "Machines of this project",
  });
  await user.click(within(places).getByRole("link", { name: /desk/ }));
  expect(await screen.findByText("pay", { selector: "strong" })).toBeVisible();
});

it("still shows the projects when GitHub cannot be read", async () => {
  hubAnswers();
  projectsAnswer();
  server.use(
    http.get(
      "*/api/machines/m1/pulls",
      () => new HttpResponse(null, { status: 502 }),
    ),
  );
  renderApp("/projects");

  expect(
    await screen.findByText("The pull requests could not be read."),
  ).toBeVisible();
  expect(screen.getByRole("link", { name: "shop" })).toBeVisible();
});

it("keeps an older part that has the title of the current one", async () => {
  hubAnswers();
  projectsAnswer({
    handoff: {
      file: "HANDOFF.md",
      at: minutesAgo(1),
      current: { title: "Open now", text: "new" },
      whole: "## Open now\nnew\n## Open now\nolder",
    },
  });
  renderApp("/machines/m1/projects/shop");

  const rest = await screen.findByRole("region", {
    name: "The rest of the handoff",
  });
  expect(within(rest).getAllByText("Open now")).toHaveLength(1);
});

it("says so when a handoff has no part for what is left", async () => {
  hubAnswers();
  projectsAnswer({
    handoff: {
      file: "HANDOFF.md",
      at: minutesAgo(1),
      current: { title: "", text: "" },
      whole: "all of it",
    },
  });
  renderApp("/machines/m1/projects/shop");

  expect(
    await screen.findByText(/has no part that says what is left/),
  ).toBeVisible();
});

it("asks for the folder when an agent shows no project", async () => {
  hubAnswers({ machines: [desk, laptop] });
  projectsAnswer({ projects: { m1: [] } });
  renderApp("/projects");

  expect(await screen.findByText(/No project to show/)).toBeVisible();
});

it("names the machine whose projects cannot be read", async () => {
  hubAnswers();
  projectsAnswer();
  server.use(
    http.get(
      "*/api/machines/m1/projects",
      () => new HttpResponse(null, { status: 500 }),
    ),
  );
  renderApp("/projects");

  expect(
    await screen.findByText(
      "The projects of desk could not be read.",
      {},
      { timeout: 10_000 },
    ),
  ).toBeVisible();
}, 15_000);

it("resumes a past conversation and stays in it while it starts", async () => {
  hubAnswers({ profiles: { m1: ["main", "second"] } });
  projectsAnswer({
    past: ["Pay by card", "two", "three", "four"].map((title, index) => ({
      id: `p${index}`,
      title,
      at: minutesAgo(30),
      tokens: 80_000,
      advice: { profile: "second", handOver: false },
    })),
  });
  const terminal = {
    id: "t9",
    title: "second · shop",
    startedAt: minutesAgo(0),
    exited: false,
    exitCode: 0,
  };
  const asked: unknown[] = [];
  const answers = [409];
  server.use(
    http.post(
      "*/api/machines/m1/projects/shop/conversations/p0/resume",
      async ({ request }) => {
        asked.push(await request.json());
        return HttpResponse.json(terminal, { status: answers.shift() ?? 201 });
      },
    ),
    http.get("*/api/machines/m1/terminals", () =>
      HttpResponse.json({ terminals: [terminal] }),
    ),
    http.get("*/api/machines/m1/sessions/p0/messages", () =>
      HttpResponse.json({
        transcript: "t",
        from: 0,
        to: 1,
        reset: false,
        messages: [
          { id: "0-0", kind: "user", at: minutesAgo(30), text: "Add the card" },
        ],
      }),
    ),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/projects/shop");

  const list = await screen.findByRole("list", { name: "Past conversations" });
  expect(within(list).getAllByRole("listitem")).toHaveLength(3);
  expect(await within(list).findAllByText("second")).toHaveLength(3);
  expect(within(list).getAllByText(/^30 min · 80k tokens/)).toHaveLength(3);
  await user.click(screen.getByRole("button", { name: "Show all 4" }));
  expect(within(list).getAllByRole("listitem")).toHaveLength(4);

  const resume = within(list).getByRole("button", {
    name: "Resume: Pay by card",
  });
  await user.click(resume);
  expect(await within(list).findByText(/is open again/)).toBeVisible();
  await user.click(resume);

  expect(
    await screen.findByRole("heading", { level: 1, name: "Pay by card" }),
  ).toBeVisible();
  expect(await screen.findByText("Add the card")).toBeVisible();
  expect(screen.getByText("Resuming…")).toBeVisible();
  expect(screen.getByRole("link", { name: "Terminal" })).toHaveAttribute(
    "href",
    "/machines/m1/terminals/t9",
  );
  const request = { profile: "second", handOver: false };
  expect(asked).toEqual([request, request]);
});

it("offers to hand a long conversation over before resuming it all", async () => {
  hubAnswers({ profiles: { m1: ["main", "second"] } });
  const long = { title: "Long", at: minutesAgo(30), tokens: 180_000 };
  projectsAnswer({
    past: [
      { ...long, id: "p0", advice: { profile: "second", handOver: true } },
      { ...long, id: "p1", title: "Stuck", advice: { handOver: true } },
    ],
  });
  const asked: unknown[] = [];
  server.use(
    http.post(
      "*/api/machines/m1/projects/shop/conversations/p0/resume",
      async ({ request }) => {
        asked.push(await request.json());
        return HttpResponse.json({ error: "no" }, { status: 500 });
      },
    ),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/projects/shop");

  const resume = await screen.findByRole("button", { name: "Resume: Long" });
  await user.click(resume);
  expect(asked).toEqual([]);
  await user.click(screen.getByRole("button", { name: "Write the handoff" }));
  expect(await screen.findByText(/could not be resumed/)).toBeVisible();
  await user.click(screen.getByRole("button", { name: "Resume it all" }));
  await waitFor(() =>
    expect(asked).toEqual([
      { profile: "second", handOver: true },
      { profile: "second", handOver: false },
    ]),
  );
  await user.click(resume);
  expect(
    screen.queryByRole("button", { name: "Resume it all" }),
  ).not.toBeInTheDocument();

  expect(screen.getByText(/no profile has room left/)).toBeVisible();
  expect(screen.getByRole("button", { name: "Resume: Stuck" })).toBeDisabled();
});

it("opens a new session in the folder of the project and goes to its conversation", async () => {
  hubAnswers({ profiles: { m1: ["main", "second"] } });
  projectsAnswer();
  let sessionsAre: (sessions: unknown[]) => void = () => {};
  const asked: unknown[] = [];
  const answers = [500];
  server.use(
    channel.addEventListener("connection", ({ client }) => {
      sessionsAre = (sessions) => client.send(sessionsFrame("m1", sessions));
    }),
    http.post("*/api/machines/m1/terminals", async ({ request }) => {
      asked.push(await request.json());
      return HttpResponse.json(
        {
          id: "t9",
          title: "second · shop",
          startedAt: minutesAgo(0),
          exited: false,
          exitCode: 0,
        },
        { status: answers.shift() ?? 201 },
      );
    }),
    http.get("*/api/machines/m1/sessions/new/messages", () =>
      HttpResponse.json({ error: "no transcript" }, { status: 404 }),
    ),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/projects/shop");

  await user.selectOptions(
    await screen.findByRole("combobox", { name: "Profile of the new session" }),
    "second",
  );
  await user.click(screen.getByRole("button", { name: "New session" }));
  expect(await screen.findByText(/could not be opened/)).toBeVisible();
  await user.click(screen.getByRole("button", { name: "New session" }));
  expect(
    await screen.findByRole("button", { name: "Opening…" }),
  ).toBeDisabled();

  sessionsAre([{ ...session, id: "new", status: "idle", terminalId: "t9" }]);
  expect(
    await screen.findByRole("textbox", { name: "Message to Claude" }),
  ).toBeVisible();
  const request = { kind: "claude", profile: "second", cwd: shop.folder };
  expect(asked).toEqual([request, request]);
});

it("offers a way back only to a page that the top bar does not reach", async () => {
  hubAnswers({ sessions: { m1: [session] } });
  projectsAnswer();
  server.use(
    http.get("*/api/machines/m1/sessions/s1/messages", () =>
      HttpResponse.json({ error: "no transcript" }, { status: 404 }),
    ),
  );
  const user = userEvent.setup();
  renderApp("/projects");

  await user.click(await screen.findByRole("link", { name: "shop" }));
  const open = await screen.findByRole("link", { name: "Pay by card" });
  expect(screen.queryByRole("button", { name: "Back" })).toBeNull();
  await user.click(open);
  expect(
    await screen.findByRole("heading", { name: "Pay by card" }),
  ).toBeVisible();
  await user.click(screen.getByRole("button", { name: "Back" }));
  expect(await screen.findByRole("heading", { name: "shop" })).toBeVisible();
});

const resumedIn = {
  id: "t9",
  title: "main · shop",
  startedAt: minutesAgo(0),
  exited: false,
  exitCode: 0,
};

async function resumeFromProject(
  terminals: () => Promise<Response> | Response,
  before: (queryClient: QueryClient) => void = () => {},
) {
  hubAnswers({ profiles: { m1: ["main"] } });
  projectsAnswer({
    past: [
      {
        id: "p0",
        title: "Pay by card",
        at: minutesAgo(30),
        tokens: 80_000,
        advice: { profile: "main", handOver: false },
      },
    ],
  });
  server.use(
    http.post("*/api/machines/m1/projects/shop/conversations/p0/resume", () =>
      HttpResponse.json(resumedIn, { status: 201 }),
    ),
    http.get("*/api/machines/m1/terminals", terminals),
    http.get(
      "*/api/machines/m1/sessions/p0/messages",
      () => new HttpResponse(null, { status: 404 }),
    ),
  );
  const user = userEvent.setup();
  before(renderApp("/machines/m1/projects/shop").queryClient);
  await user.click(
    await screen.findByRole("button", { name: "Resume: Pay by card" }),
  );
}

it("waits for a resumed conversation although the list of terminals is an old one", async () => {
  await resumeFromProject(
    () => new Promise(() => {}),
    (queryClient) => queryClient.setQueryData(queryKeys.terminals("m1"), []),
  );

  expect(await screen.findByText("Resuming…")).toBeVisible();
  expect(screen.queryByText(/Claude stopped before/)).toBeNull();
});

it("waits for a resumed conversation although an older answer is on its way", async () => {
  let asked = 0;
  let answerFirst = () => {};
  await resumeFromProject(
    () => {
      asked += 1;
      if (asked > 1) return HttpResponse.json({ terminals: [resumedIn] });
      return new Promise((resolve) => {
        answerFirst = () => resolve(HttpResponse.json({ terminals: [] }));
      });
    },
    (queryClient) => {
      void queryClient
        .fetchQuery({
          queryKey: queryKeys.terminals("m1"),
          queryFn: () => terminalsApi.list("m1"),
        })
        .catch(() => {});
    },
  );

  expect(await screen.findByText("Resuming…")).toBeVisible();
  answerFirst();
  await waitFor(() => expect(asked).toBe(2));
  expect(screen.getByText("Resuming…")).toBeVisible();
});

it("tells when a resumed conversation stopped at once", async () => {
  await resumeFromProject(() =>
    HttpResponse.json({ terminals: [{ ...resumedIn, exited: true }] }),
  );

  expect(await screen.findByText(/Claude stopped before/)).toBeVisible();
});
