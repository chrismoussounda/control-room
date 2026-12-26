import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { expect, it } from "vitest";
import { desk, hubAnswers, laptop } from "@/test/hub";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";

const minutesAgo = (minutes: number) =>
  new Date(Date.now() - minutes * 60_000).toISOString();

function journalAnswers(entries: unknown[]) {
  server.use(http.get("*/api/journal", () => HttpResponse.json({ entries })));
}

it("lists the machines with their state and the journal, from the top bar", async () => {
  hubAnswers({
    machines: [
      desk,
      { ...laptop, online: false, lastSeenAt: minutesAgo(12) },
      { ...desk, id: "m3", name: "tower", online: false },
    ],
  });
  journalAnswers([
    {
      id: 2,
      at: "2026-12-26T10:00:00Z",
      kind: "terminal_opened",
      machine: "desk",
      detail: "shell · bank",
    },
    {
      id: 1,
      at: "2026-12-26T09:00:00Z",
      kind: "something_new",
      machine: "",
      detail: "",
    },
  ]);
  const user = userEvent.setup();
  renderApp("/");

  await user.click(await screen.findByRole("link", { name: "Machines" }));

  const list = await screen.findByRole("list", { name: "Machines" });
  const rows = within(list).getAllByRole("listitem");
  expect(rows[0]).toHaveTextContent("desk");
  expect(rows[0]).toHaveTextContent("Online");
  expect(rows[1]).toHaveTextContent("Last seen: 12 min");
  expect(rows[2]).toHaveTextContent("Never connected");
  const journal = await screen.findByRole("list", { name: "Journal" });
  const entries = within(journal).getAllByRole("listitem");
  expect(entries[0]).toHaveTextContent("Terminal opened");
  expect(entries[0]).toHaveTextContent("shell · bank");
  expect(entries[1]).toHaveTextContent("something_new");
});

it("gives a code to enrol a machine, with the command to run there", async () => {
  hubAnswers();
  journalAnswers([]);
  server.use(
    http.post("*/api/machines/codes", () =>
      HttpResponse.json(
        { code: "ABCD-1234", expiresAt: "2026-12-26T10:10:00Z" },
        { status: 201 },
      ),
    ),
  );
  const user = userEvent.setup();
  renderApp("/machines");

  await user.click(
    await screen.findByRole("button", { name: "Enrol a machine" }),
  );

  expect(await screen.findByText("ABCD-1234")).toBeInTheDocument();
  expect(screen.getByText(/^valid until \d/)).toBeInTheDocument();
  expect(
    screen.getByText(
      `agent enrol -hub ${window.location.origin} -code ABCD-1234`,
    ),
  ).toBeInTheDocument();
  expect(screen.getByText("Nothing in the journal.")).toBeInTheDocument();
});

it("gives a code to add a device, and says when the hub gives none", async () => {
  hubAnswers();
  journalAnswers([]);
  server.use(
    http.post("*/api/auth/codes", () =>
      HttpResponse.json(
        { code: "WXYZ-9876", expiresAt: "2026-12-26T10:10:00Z" },
        { status: 201 },
      ),
    ),
    http.post(
      "*/api/machines/codes",
      () => new HttpResponse(null, { status: 500 }),
    ),
  );
  const user = userEvent.setup();
  renderApp("/machines");

  await user.click(await screen.findByRole("button", { name: "Add a device" }));
  expect(await screen.findByText("WXYZ-9876")).toBeInTheDocument();

  await user.click(screen.getByRole("button", { name: "Enrol a machine" }));
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "The hub gave no code.",
  );
});

it("revokes a machine after a second press", async () => {
  hubAnswers({ machines: [desk, laptop] });
  journalAnswers([]);
  const revoked: string[] = [];
  server.use(
    http.delete("*/api/machines/:machine", ({ params }) => {
      revoked.push(String(params.machine));
      hubAnswers({ machines: [desk] });
      return new HttpResponse(null, { status: 204 });
    }),
  );
  const user = userEvent.setup();
  renderApp("/machines");

  const list = await screen.findByRole("list", { name: "Machines" });
  const [, second] = within(list).getAllByRole("listitem");
  await user.click(within(second).getByRole("button", { name: "Revoke" }));
  expect(revoked).toEqual([]);
  expect(within(list).getAllByRole("button", { name: "Revoke" })).toHaveLength(
    1,
  );
  await user.click(
    within(second).getByRole("button", { name: "Confirm revoke" }),
  );

  await waitFor(() =>
    expect(within(list).getAllByRole("listitem")).toHaveLength(1),
  );
  expect(revoked).toEqual(["m2"]);
});

it("offers to enrol a machine when there is none", async () => {
  hubAnswers({ machines: [] });
  journalAnswers([]);
  const user = userEvent.setup();
  renderApp("/");

  await user.click(
    await screen.findByRole("link", { name: "Enrol a machine" }),
  );

  expect(
    await screen.findByRole("button", { name: "Enrol a machine" }),
  ).toBeInTheDocument();
});
