import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, delay, http } from "msw";
import { afterEach, expect, it, vi } from "vitest";
import {
  desk,
  hubAnswers,
  laptop,
  machinesFrame,
  sessionsFrame,
} from "@/test/hub";
import { onAPhone } from "@/test/phone";
import { renderApp } from "@/test/render-app";
import { channel, server } from "@/test/server";

const keys = vi.hoisted(() => ({ press: vi.fn(), toggleCtrl: vi.fn() }));

// xterm draws on a canvas and measures fonts, which jsdom cannot do.
vi.mock("@/hooks/use-terminal-stream", () => ({
  useTerminalStream: () => ({
    containerRef: { current: null },
    state: "open",
    exitCode: undefined,
    takesKeys: true,
    ctrl: false,
    ...keys,
  }),
}));

afterEach(() => vi.unstubAllGlobals());

const shell = {
  id: "ab12",
  title: "shell · bank",
  startedAt: "2026-12-25T10:00:00Z",
  exited: false,
  exitCode: 0,
};

const profiles = { m1: ["claude", "claude-profile3"] };

function agentAnswers(terminals: unknown[]) {
  hubAnswers({ profiles, terminals: { m1: terminals } });
}

it("opens a Claude session for the chosen profile and shows its terminal", async () => {
  agentAnswers([]);
  const asked: unknown[] = [];
  server.use(
    http.post("*/api/machines/m1/terminals", async ({ request }) => {
      asked.push(await request.json());
      agentAnswers([{ ...shell, title: "claude-profile3 · bank" }]);
      return HttpResponse.json(
        { ...shell, title: "claude-profile3 · bank" },
        { status: 201 },
      );
    }),
  );
  const user = userEvent.setup();
  renderApp("/");

  const form = await screen.findByRole("form", { name: "New terminal" });
  await user.selectOptions(
    within(form).getByRole("combobox", { name: "What to open" }),
    await within(form).findByRole("option", {
      name: "Claude (claude-profile3)",
    }),
  );
  await user.click(within(form).getByRole("combobox", { name: "Folder" }));
  await user.paste("C:\\work\\bank");
  await user.click(within(form).getByRole("button", { name: "Open" }));

  expect(
    await screen.findByRole("heading", { name: "claude-profile3 · bank" }),
  ).toBeInTheDocument();
  expect(screen.getByRole("status")).toHaveTextContent("Connected");
  expect(asked).toEqual([
    { kind: "claude", profile: "claude-profile3", cwd: "C:\\work\\bank" },
  ]);
});

it("shows the room of each profile and starts on the best one until a field is touched", async () => {
  hubAnswers();
  let best = "claude-profile3";
  const window = (used: number) => ({ used, resetsAt: "2030-01-01T10:00:00Z" });
  server.use(
    http.get("*/api/machines/m1/profiles", () =>
      HttpResponse.json({
        profiles: ["claude", "claude-profile3"],
        limits: {
          claude: { fiveHour: window(90), sevenDay: window(40) },
          "claude-profile3": { fiveHour: window(10) },
        },
        working: { claude: 2 },
        best,
      }),
    ),
  );
  const user = userEvent.setup();
  const { queryClient } = renderApp("/");

  const form = await screen.findByRole("form", { name: "New terminal" });
  const what = within(form).getByRole("combobox", { name: "What to open" });
  await waitFor(() => expect(what).toHaveValue("m1/claude-profile3"));
  const rooms = within(form).getByRole("list", {
    name: "Room left per profile",
  });
  const [first, second] = within(rooms).getAllByRole("listitem");
  expect(first).toHaveTextContent(
    /claude5h: 10% left.*week: 60% left, resets .*2 sessions at work counted$/,
  );
  expect(second).toHaveTextContent(/5h: 90% left.*advised$/);

  best = "claude";
  await queryClient.refetchQueries();
  await waitFor(() => expect(what).toHaveValue("m1/claude"));

  await user.type(
    within(form).getByRole("combobox", { name: "Folder" }),
    "work",
  );
  best = "claude-profile3";
  await queryClient.refetchQueries();
  await waitFor(() => expect(second).toHaveTextContent("advised"));
  expect(what).toHaveValue("m1/claude");
});

it("keeps the profiles of two machines apart, each with its best one", async () => {
  hubAnswers({ machines: [desk, laptop] });
  const best = { m1: "claude", m2: "claude-profile3" };
  const asked: unknown[] = [];
  server.use(
    http.get("*/api/machines/:machine/profiles", ({ params }) =>
      HttpResponse.json({
        profiles: ["claude", "claude-profile3"],
        limits: {
          claude: {
            fiveHour: { used: 10, resetsAt: "2030-01-01T10:00:00Z" },
          },
        },
        best: best[params.machine as keyof typeof best],
        signedOut: params.machine === "m2" ? ["claude"] : undefined,
      }),
    ),
    http.post("*/api/machines/:machine/terminals", async (call) => {
      asked.push([call.params.machine, await call.request.json()]);
      return HttpResponse.json(shell, { status: 201 });
    }),
  );
  const user = userEvent.setup();
  const { queryClient } = renderApp("/");

  const form = await screen.findByRole("form", { name: "New terminal" });
  const what = within(form).getByRole("combobox", { name: "What to open" });
  await waitFor(() => expect(what).toHaveValue("m1/claude"));
  const onDesk = within(what).getByRole("group", { name: "desk" });
  const onLaptop = within(what).getByRole("group", { name: "laptop" });
  expect(
    within(onDesk).getByRole("option", { name: "Claude (claude)" }),
  ).toBeInTheDocument();
  const signedOut = await within(onLaptop).findByRole("option", {
    name: "Claude (claude), not signed in",
  });
  expect(
    within(form).getByRole("list", { name: "Room left per profile on laptop" }),
  ).toBeInTheDocument();

  const filter = screen.getByRole("combobox", { name: "Machines shown" });
  await user.type(
    within(form).getByRole("combobox", { name: "Folder" }),
    "work",
  );
  await user.selectOptions(filter, "laptop");
  await waitFor(() => expect(what).toHaveValue("m2/claude-profile3"));
  expect(within(what).queryByRole("group", { name: "desk" })).toBeNull();
  expect(
    within(form).queryByRole("list", { name: "Room left per profile on desk" }),
  ).toBeNull();
  best.m2 = "claude";
  await queryClient.refetchQueries();
  expect(what).toHaveValue("m2/claude-profile3");

  await user.selectOptions(filter, "All machines");
  await user.selectOptions(
    what,
    within(what).getByRole("option", { name: signedOut.textContent! }),
  );
  expect(form).toHaveTextContent("This profile is not signed in");
  await user.click(within(form).getByRole("button", { name: "Open" }));
  await waitFor(() =>
    expect(asked).toEqual([
      ["m2", { kind: "claude", profile: "claude", cwd: "work" }],
    ]),
  );
});

it("keeps a shell that was picked when the machine changes", async () => {
  hubAnswers({ machines: [desk, laptop] });
  server.use(
    http.get("*/api/machines/:machine/profiles", () =>
      HttpResponse.json({ profiles: ["claude"], best: "claude" }),
    ),
  );
  const user = userEvent.setup();
  renderApp("/");

  const form = await screen.findByRole("form", { name: "New terminal" });
  const what = within(form).getByRole("combobox", { name: "What to open" });
  await waitFor(() => expect(what).toHaveValue("m1/claude"));
  await user.selectOptions(what, "m1/shell");
  await user.selectOptions(
    screen.getByRole("combobox", { name: "Machines shown" }),
    "laptop",
  );

  expect(
    await within(what).findByRole("option", { name: "Claude (claude)" }),
  ).toBeInTheDocument();
  expect(what).toHaveValue("m2/shell");
});

it("names the machine only when there are several, and offers those online", async () => {
  const machines = [{ ...desk, online: false }, laptop];
  hubAnswers({ machines, profiles: { m2: ["claude"] } });
  renderApp("/");

  const form = await screen.findByRole("form", { name: "New terminal" });
  const what = within(form).getByRole("combobox", { name: "What to open" });
  expect(what).toHaveValue("m2/shell");
  expect(form).toHaveTextContent(/on\s*laptop\s*in/);
  expect(
    within(what).getByRole("group", { name: "desk (offline)" }),
  ).toBeDisabled();
  expect(
    await within(what).findByRole("option", { name: "Claude (claude)" }),
  ).toBeEnabled();
});

it("cannot open a terminal on a machine that is offline", async () => {
  hubAnswers({ machines: [{ ...desk, online: false }] });
  renderApp("/");

  const form = await screen.findByRole("form", { name: "New terminal" });
  expect(within(form).getByRole("button", { name: "Open" })).toBeDisabled();
  expect(within(form).getByRole("alert")).toHaveTextContent(
    "This machine is offline.",
  );
  expect(within(form).queryByRole("group")).not.toBeInTheDocument();
});

it("says so when the folder does not exist", async () => {
  agentAnswers([]);
  server.use(
    http.post("*/api/machines/m1/terminals", () =>
      HttpResponse.json({ error: "not a folder" }, { status: 400 }),
    ),
  );
  const user = userEvent.setup();
  renderApp("/");

  const form = await screen.findByRole("form", { name: "New terminal" });
  await user.click(within(form).getByRole("button", { name: "Open" }));

  expect(await within(form).findByRole("alert")).toHaveTextContent(
    "This folder does not exist on this machine.",
  );
});

it("lists the open terminals and closes one", async () => {
  agentAnswers([
    shell,
    { ...shell, id: "cd34", title: "old", exited: true, exitCode: 3 },
  ]);
  const closed: string[] = [];
  server.use(
    http.delete("*/api/machines/m1/terminals/:id", ({ params }) => {
      closed.push(String(params.id));
      agentAnswers([shell]);
      return new HttpResponse(null, { status: 204 });
    }),
  );
  const user = userEvent.setup();
  renderApp("/");

  const list = await screen.findByRole("list", { name: "Terminals" });
  const items = within(list).getAllByRole("listitem");
  expect(items).toHaveLength(2);
  expect(items[1]).toHaveTextContent("Exited (code 3)");

  await user.click(within(items[1]).getByRole("button", { name: "Close" }));

  await waitFor(() =>
    expect(within(list).getAllByRole("listitem")).toHaveLength(1),
  );
  expect(closed).toEqual(["cd34"]);
});

it("says when the terminal of the page no longer exists", async () => {
  agentAnswers([]);
  renderApp("/machines/m1/terminals/gone");

  expect(
    await screen.findByText("This terminal no longer exists."),
  ).toBeInTheDocument();
});

it("closes the terminal of the page after a second press", async () => {
  agentAnswers([shell]);
  const closed: string[] = [];
  server.use(
    http.delete("*/api/machines/m1/terminals/:id", ({ params }) => {
      closed.push(String(params.id));
      agentAnswers([]);
      return new HttpResponse(null, { status: 204 });
    }),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/terminals/ab12");

  await user.click(await screen.findByRole("button", { name: "Close" }));
  expect(closed).toEqual([]);
  await user.click(screen.getByRole("button", { name: "Confirm close" }));

  expect(
    await screen.findByRole("form", { name: "New terminal" }),
  ).toBeInTheDocument();
  expect(closed).toEqual(["ab12"]);
});

it("does not ask a machine that is offline for its terminals", async () => {
  hubAnswers({ machines: [{ ...desk, online: false }] });
  let asked = 0;
  server.use(
    http.get("*/api/machines/m1/terminals", () => {
      asked += 1;
      return HttpResponse.json({ error: "machine offline" }, { status: 503 });
    }),
  );
  renderApp("/machines/m1/terminals/ab12");

  expect(await screen.findByRole("status")).toBeInTheDocument();
  expect(asked).toBe(0);
});

it("offers the folders of the machine's open sessions for a new terminal", async () => {
  const open = (id: string, cwd: string) => ({
    profile: "claude",
    pid: 1,
    id,
    name: id,
    cwd,
    status: "idle",
    startedAt: "2026-12-25T10:00:00Z",
    statusSince: "2026-12-25T10:00:00Z",
    contextTokens: 0,
  });
  hubAnswers({
    profiles,
    sessions: {
      m1: [
        open("a", "C:\\work\\shop"),
        open("b", "C:\\work\\bank"),
        open("c", "C:\\work\\shop"),
      ],
    },
  });
  renderApp("/");

  const form = await screen.findByRole("form", { name: "New terminal" });
  const field = within(form).getByRole("combobox", { name: "Folder" });
  await waitFor(() =>
    expect(
      [...(field as HTMLInputElement).list!.options].map(
        (option) => option.value,
      ),
    ).toEqual(["C:\\work\\bank", "C:\\work\\shop"]),
  );
});

it("stays on the machine of the form when that machine drops", async () => {
  hubAnswers({ machines: [desk, laptop], profiles });
  let push: (frame: string) => void = () => {};
  server.use(
    channel.addEventListener("connection", ({ client }) => {
      push = (frame) => client.send(frame);
    }),
  );
  const user = userEvent.setup();
  renderApp("/");
  const form = await screen.findByRole("form", { name: "New terminal" });
  await user.type(
    within(form).getByRole("combobox", { name: "Folder" }),
    "work",
  );

  push(machinesFrame([{ ...desk, online: false }, laptop]));

  await waitFor(() =>
    expect(within(form).getByRole("button", { name: "Open" })).toBeDisabled(),
  );
  expect(
    within(form).getByRole("combobox", { name: "What to open" }),
  ).toHaveValue("m1/shell");
});

it("moves to the first machine that comes up when none was online", async () => {
  const off = { ...desk, online: false };
  hubAnswers({ machines: [off, { ...laptop, online: false }], profiles });
  let push: (frame: string) => void = () => {};
  server.use(
    channel.addEventListener("connection", ({ client }) => {
      push = (frame) => client.send(frame);
    }),
  );
  const user = userEvent.setup();
  renderApp("/");
  const form = await screen.findByRole("form", { name: "New terminal" });
  await user.type(
    within(form).getByRole("combobox", { name: "Folder" }),
    "work",
  );

  push(machinesFrame([off, laptop]));

  await waitFor(() =>
    expect(
      within(form).getByRole("combobox", { name: "What to open" }),
    ).toHaveValue("m2/shell"),
  );
  expect(within(form).getByRole("button", { name: "Open" })).toBeEnabled();
});

it("shows a new terminal without waiting for the other machines", async () => {
  hubAnswers({ machines: [desk, laptop], profiles });
  let created = false;
  server.use(
    http.post("*/api/machines/m1/terminals", () => {
      created = true;
      agentAnswers([shell]);
      return HttpResponse.json(shell, { status: 201 });
    }),
    http.get("*/api/machines/m2/terminals", async () => {
      if (created) await delay("infinite");
      return HttpResponse.json({ terminals: [] });
    }),
  );
  const user = userEvent.setup();
  renderApp("/");
  const form = await screen.findByRole("form", { name: "New terminal" });
  await user.click(within(form).getByRole("button", { name: "Open" }));

  expect(
    await screen.findByRole("heading", { name: "shell · bank" }),
  ).toBeInTheDocument();
});

it("sends the keys a phone's keyboard lacks without taking the focus", async () => {
  agentAnswers([shell]);
  const user = userEvent.setup();
  renderApp("/machines/m1/terminals/ab12");
  const bar = await screen.findByRole("toolbar", { name: "Terminal keys" });

  for (const name of ["Escape", "Tab", "Shift+Tab", "Ctrl+C", "Up"])
    await user.click(within(bar).getByRole("button", { name }));
  expect(keys.press.mock.calls.flat()).toEqual([
    "escape",
    "tab",
    "backTab",
    "interrupt",
    "up",
  ]);
  await user.click(
    within(bar).getByRole("button", { name: "Ctrl for the next key" }),
  );
  expect(keys.toggleCtrl).toHaveBeenCalledOnce();
  expect(document.body).toHaveFocus();
});

it("leaves a terminal the whole height of a phone", async () => {
  onAPhone();
  hubAnswers({ machines: [desk, laptop], terminals: { m1: [shell] } });
  renderApp("/machines/m1/terminals/ab12");

  await screen.findByRole("heading", { name: "shell · bank" });
  const top = screen.getByRole("banner");
  expect(within(top).getByRole("link", { name: "Machines" })).toBeVisible();
  expect(within(top).queryByRole("combobox")).toBeNull();
  expect(within(top).queryByText("Connected")).toBeNull();
  expect(screen.queryByRole("contentinfo")).toBeNull();
});

it("offers quick replies while the terminal's session waits for an answer", async () => {
  const session = (status: string) => ({
    profile: "claude",
    pid: 1,
    id: "a",
    name: "bank",
    cwd: "/work/bank",
    status,
    startedAt: "2026-12-26T08:00:00Z",
    statusSince: "2026-12-26T09:00:00Z",
    contextTokens: 0,
    terminalId: "ab12",
  });
  hubAnswers({
    terminals: { m1: [shell] },
    sessions: { m1: [session("waiting")] },
  });
  let answered = () => {};
  server.use(
    channel.addEventListener("connection", ({ client }) => {
      answered = () => client.send(sessionsFrame("m1", [session("busy")]));
    }),
  );
  keys.press.mockClear();
  const user = userEvent.setup();
  renderApp("/machines/m1/terminals/ab12");

  const replies = await screen.findByRole("toolbar", { name: "Quick replies" });
  expect(screen.getByRole("link", { name: "Conversation" })).toHaveAttribute(
    "href",
    "/machines/m1/sessions/a",
  );
  const choice = within(replies).getByRole("button", { name: "Choice 2" });
  expect(choice).toBeDisabled();
  await waitFor(() => expect(choice).toBeEnabled());
  await user.click(choice);
  for (const button of within(replies).getAllByRole("button"))
    expect(button).toBeDisabled();
  expect(keys.press.mock.calls.flat()).toEqual(["2"]);

  answered();
  await waitFor(() => expect(replies).not.toBeInTheDocument());
});
