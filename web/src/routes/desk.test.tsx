import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { afterEach, beforeAll, beforeEach, expect, it, vi } from "vitest";
import { hubAnswers } from "@/test/hub";
import { onADesk } from "@/test/phone";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";

// xterm draws on a canvas and measures fonts, which jsdom cannot do.
vi.mock("@/hooks/use-terminal-stream", () => ({
  useTerminalStream: () => ({ containerRef: { current: null }, state: "open" }),
}));

const at = "2026-12-26T10:00:00Z";
const session = (id: string, name: string, status: string, more = {}) => ({
  profile: "claude",
  pid: 100,
  id,
  name,
  cwd: `C:\\work\\${name}`,
  status,
  startedAt: at,
  statusSince: at,
  contextTokens: 1000,
  ...more,
});

// Its first load can outlast the patience of a test.
beforeAll(() => import("@/components/desk/desk-layout"));

beforeEach(() => {
  onADesk();
  vi.stubGlobal("scrollTo", vi.fn());
  hubAnswers({
    sessions: {
      m1: [
        session("a", "bank", "busy", { terminalId: "t1" }),
        session("b", "shop", "waiting"),
        session("c", "blog", "idle"),
      ],
    },
    terminals: {
      m1: [
        { id: "t1", title: "claude · bank", startedAt: at, exited: false },
        { id: "t2", title: "shell · notes", startedAt: at, exited: false },
      ].map((terminal) => ({ ...terminal, exitCode: 0 })),
    },
  });
  server.use(
    http.get("*/api/machines/m1/sessions/:id/messages", ({ params }) =>
      HttpResponse.json({
        transcript: "t",
        from: 0,
        to: 10,
        reset: false,
        messages: [
          { id: "1", kind: "user", at, text: `said in ${String(params.id)}` },
        ],
      }),
    ),
    http.delete(
      "*/api/machines/m1/terminals/t2",
      () => new HttpResponse(null, { status: 204 }),
    ),
  );
});

afterEach(() => vi.unstubAllGlobals());

const column = () =>
  screen.findByRole("navigation", { name: "Sessions and tools" });
const row = async (name: RegExp) =>
  within(await column()).findByRole("link", { name });
const panes = () =>
  screen.getAllByRole("tablist").map((list) =>
    within(list)
      .getAllByRole("tab")
      .map(
        (tab) =>
          (tab.ariaSelected === "true" ? "+" : "") + tab.textContent.trim(),
      ),
  );

it("lists everything beside the work, and a session's terminal only once", async () => {
  renderApp("/");

  expect(await row(/bank/)).toBeInTheDocument();
  expect(await row(/shell · notes/)).toBeInTheDocument();
  const list = within(await column());
  expect(list.queryByRole("link", { name: /claude · bank/ })).toBeNull();
  expect(
    await screen.findByText(
      "Choose a session on the left, or open a terminal.",
    ),
  ).toBeInTheDocument();
});

it("opens sessions in tabs, and marks the one in use", async () => {
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");

  expect(await screen.findByText("said in a")).toBeInTheDocument();
  await waitFor(() => expect(panes()).toEqual([["+bank"]]));
  await user.click(await row(/blog/));

  expect(await screen.findByText("said in c")).toBeVisible();
  await waitFor(() => expect(panes()).toEqual([["bank", "+blog"]]));
  expect(await row(/blog/)).toHaveAttribute("aria-current", "page");
  expect(await row(/bank/)).not.toHaveAttribute("aria-current");
  expect(screen.queryByRole("button", { name: "Back" })).toBeNull();

  await user.click(screen.getByRole("tab", { name: /bank/ }));
  await waitFor(async () =>
    expect(await row(/bank/)).toHaveAttribute("aria-current", "page"),
  );
});

it("opens a session beside with Alt-click or its button", async () => {
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");
  await screen.findByText("said in a");

  fireEvent.click(await row(/shop/), { altKey: true });
  await waitFor(() => expect(panes()).toEqual([["+bank"], ["+shop"]]));

  await user.click(screen.getByRole("button", { name: "Open blog beside" }));
  await waitFor(() =>
    expect(panes()).toEqual([["+bank"], ["+shop"], ["+blog"]]),
  );
  for (const id of ["a", "b", "c"])
    expect(await screen.findByText(`said in ${id}`)).toBeVisible();
});

it("shows side by side the sessions at work or waiting", async () => {
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/c");
  await screen.findByText("said in c");

  await user.click(screen.getByRole("button", { name: /Side by side/ }));

  await waitFor(() => expect(panes()).toEqual([["+shop", "blog"], ["+bank"]]));
});

it("a start tab gives way to what is opened, in its own pane", async () => {
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");
  await screen.findByText("said in a");

  await user.click(screen.getByRole("button", { name: "New tab" }));
  await waitFor(() => expect(panes()).toEqual([["bank", "+New tab"]]));
  await user.click(await row(/shop/));
  await waitFor(() => expect(panes()).toEqual([["bank", "+shop"]]));
});

it("closing a terminal closes its tab and leaves the others", async () => {
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");
  await screen.findByText("said in a");
  await user.click(await row(/shell · notes/));
  await waitFor(() => expect(panes()).toEqual([["bank", "+shell · notes"]]));

  await user.click(await screen.findByRole("button", { name: "Close" }));
  await user.click(
    await screen.findByRole("button", { name: "Confirm close" }),
  );
  await waitFor(() => expect(panes()).toEqual([["+bank"]]));
});

it("keeps the tabs while another page takes their place", async () => {
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");
  await screen.findByText("said in a");

  await user.click(screen.getByRole("link", { name: "Machines" }));
  expect(
    await screen.findByRole("button", { name: "Enrol a machine" }),
  ).toBeInTheDocument();
  expect(screen.queryByRole("tab")).toBeNull();
  expect(await row(/bank/)).not.toHaveAttribute("aria-current");

  await user.click(screen.getByRole("link", { name: "Régie" }));
  await waitFor(() => expect(panes()).toEqual([["+bank"]]));
});

it("closing a tab of another pane leaves the reader where they are", async () => {
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");
  await screen.findByText("said in a");
  fireEvent.click(await row(/shop/), { altKey: true });
  await waitFor(() => expect(panes()).toHaveLength(2));
  fireEvent.click(await row(/blog/), { altKey: true });
  await waitFor(() => expect(panes()).toHaveLength(3));

  await user.click(screen.getByLabelText("Close shop"));
  await waitFor(() => expect(panes()).toEqual([["+bank"], ["+blog"]]));
  expect(await row(/blog/)).toHaveAttribute("aria-current", "page");
});

it("a terminal opens in the place it was asked from, wherever one went since", async () => {
  let answer = () => {};
  const held = new Promise<void>((resolve) => (answer = resolve));
  server.use(
    http.post("*/api/machines/m1/terminals", async () => {
      await held;
      return HttpResponse.json({
        id: "t9",
        title: "shell · new",
        startedAt: at,
        exited: false,
        exitCode: 0,
      });
    }),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/sessions/a");
  await screen.findByText("said in a");
  await user.click(screen.getByRole("button", { name: "New tab" }));
  const form = await screen.findByRole("form", { name: "New terminal" });
  await user.click(within(form).getByRole("button", { name: "Open" }));
  await user.click(screen.getByRole("tab", { name: /bank/ }));
  answer();

  await waitFor(() =>
    expect(panes()).toEqual([
      ["+bank", expect.not.stringContaining("New tab")],
    ]),
  );
});
