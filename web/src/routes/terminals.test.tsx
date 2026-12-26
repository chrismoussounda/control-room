import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { expect, it, vi } from "vitest";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";

// xterm draws on a canvas and measures fonts, which jsdom cannot do.
vi.mock("@/hooks/use-terminal-stream", () => ({
  useTerminalStream: () => ({
    containerRef: { current: null },
    state: "open",
    exitCode: undefined,
  }),
}));

const shell = {
  id: "ab12",
  title: "shell · bank",
  startedAt: "2026-12-25T10:00:00Z",
  exited: false,
  exitCode: 0,
};

function agentAnswers(terminals: unknown[]) {
  server.use(
    http.get("*/api/sessions", () => HttpResponse.json({ sessions: [] })),
    http.get("*/api/profiles", () =>
      HttpResponse.json({ profiles: ["claude", "claude-profile3"] }),
    ),
    http.get("*/api/terminals", () => HttpResponse.json({ terminals })),
  );
}

it("opens a Claude session for the chosen profile and shows its terminal", async () => {
  agentAnswers([]);
  const asked: unknown[] = [];
  server.use(
    http.post("*/api/terminals", async ({ request }) => {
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
    await within(form).findByRole("combobox"),
    await within(form).findByRole("option", {
      name: "Claude (claude-profile3)",
    }),
  );
  await user.click(within(form).getByRole("textbox"));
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

it("says so when the folder does not exist", async () => {
  agentAnswers([]);
  server.use(
    http.post("*/api/terminals", () =>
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
    http.delete("*/api/terminals/:id", ({ params }) => {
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
  renderApp("/terminals/gone");

  expect(
    await screen.findByText("This terminal no longer exists."),
  ).toBeInTheDocument();
});

it("closes the terminal of the page after a second press", async () => {
  agentAnswers([shell]);
  const closed: string[] = [];
  server.use(
    http.delete("*/api/terminals/:id", ({ params }) => {
      closed.push(String(params.id));
      agentAnswers([]);
      return new HttpResponse(null, { status: 204 });
    }),
  );
  const user = userEvent.setup();
  renderApp("/terminals/ab12");

  await user.click(await screen.findByRole("button", { name: "Close" }));
  expect(closed).toEqual([]);
  await user.click(screen.getByRole("button", { name: "Confirm close" }));

  expect(
    await screen.findByRole("form", { name: "New terminal" }),
  ).toBeInTheDocument();
  expect(closed).toEqual(["ab12"]);
});
