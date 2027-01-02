import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { expect, it } from "vitest";
import {
  desk,
  hubAnswers,
  laptop,
  machinesFrame,
  sessionsFrame,
} from "@/test/hub";
import { renderApp } from "@/test/render-app";
import { channel, server } from "@/test/server";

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

it("lists the sessions, the ones waiting for the user first", async () => {
  hubAnswers({
    sessions: {
      m1: [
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
      ],
    },
  });

  renderApp("/");

  const yours = await screen.findByRole("region", { name: "Your turn" });
  const working = screen.getByRole("region", { name: "Working" });
  expect(
    yours.compareDocumentPosition(working) & Node.DOCUMENT_POSITION_FOLLOWING,
  ).toBeTruthy();
  const [waiting] = within(yours).getAllByRole("listitem");
  for (const text of [
    "shop",
    "Waiting for your answer",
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
  expect(
    screen.queryByRole("combobox", { name: "Machines shown" }),
  ).not.toBeInTheDocument();
  expect(waiting).not.toHaveTextContent("desk");
});

it("tells which sessions share their work, on machines that are not shown too", async () => {
  const checkout = {
    root: "/work/shop",
    branch: "main",
    repository: "acme/shop",
  };
  hubAnswers({
    machines: [desk, laptop],
    sessions: {
      m1: [
        session({ checkout }),
        session({ id: "b", pid: 200, name: "shop", checkout }),
      ],
      m2: [session({ id: "c", name: "till", status: "idle", checkout })],
    },
  });
  const user = userEvent.setup();
  renderApp("/");
  await user.selectOptions(
    await screen.findByRole("combobox", { name: "Machines shown" }),
    "desk",
  );

  const working = await screen.findByRole("region", { name: "Working" });
  const [bank] = within(working).getAllByRole("listitem");
  expect(within(bank).getByText("Same folder as shop")).toBeInTheDocument();
  expect(
    within(bank).getByText("Same branch as till (laptop)"),
  ).toBeInTheDocument();

  await user.click(within(bank).getByRole("link", { name: "bank" }));
  expect(await screen.findByText("Same folder as shop")).toBeInTheDocument();
});

it("says so when no session is open", async () => {
  hubAnswers();

  renderApp("/");

  expect(
    await screen.findByText("No Claude session is open on this machine."),
  ).toBeInTheDocument();
  expect(document.title).toBe("Régie");
  expect(
    screen.queryByRole("region", { name: "Idle" }),
  ).not.toBeInTheDocument();
});

it("says so when no machine is enrolled", async () => {
  hubAnswers({ machines: [] });

  renderApp("/");

  expect(
    await screen.findByText("No machine is enrolled."),
  ).toBeInTheDocument();
  expect(
    screen.queryByRole("form", { name: "New terminal" }),
  ).not.toBeInTheDocument();
});

it("reports an unreachable hub and reconnects on demand", async () => {
  let down = true;
  server.use(
    http.get("*/api/machines", () => new HttpResponse(null, { status: 502 })),
    channel.addEventListener("connection", ({ client }) => {
      if (down) return client.close();
      client.send(machinesFrame([desk]));
      client.send(sessionsFrame("m1", [session({})]));
    }),
  );

  renderApp("/");

  expect(await screen.findByRole("alert")).toHaveTextContent(
    "Cannot reach the hub.",
  );
  expect(screen.getByText("Hub unreachable")).toBeInTheDocument();
  expect(document.title).toBe("Régie");

  down = false;
  await userEvent.click(screen.getByRole("button", { name: "Try again" }));

  expect(
    await screen.findByRole("region", { name: "Working" }),
  ).toBeInTheDocument();
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();
});

it("shows the list the hub pushes", async () => {
  hubAnswers({ sessions: { m1: [session({})] } });
  let push: (frame: string) => void = () => {};
  server.use(
    channel.addEventListener("connection", ({ client }) => {
      push = (frame) => client.send(frame);
    }),
  );
  renderApp("/");
  await screen.findByRole("region", { name: "Working" });

  push(sessionsFrame("m1", [session({ name: "pushed", status: "waiting" })]));

  const yours = await screen.findByRole("region", { name: "Your turn" });
  expect(within(yours).getByText("pushed")).toBeInTheDocument();
  expect(document.title).toBe("(1) Régie");
  expect(within(yours).getByText("Waiting for you")).toBeInTheDocument();
});

it("names the machine of each session and shows only the machine picked", async () => {
  hubAnswers({
    machines: [desk, laptop],
    sessions: {
      m1: [session({ status: "waiting" })],
      m2: [session({ name: "shop", status: "waiting" })],
    },
  });
  const user = userEvent.setup();
  renderApp("/");

  const yours = await screen.findByRole("region", { name: "Your turn" });
  const rows = within(yours).getAllByRole("listitem");
  expect(rows).toHaveLength(2);
  expect(rows[0]).toHaveTextContent("Machine desk");
  expect(document.title).toBe("(2) Régie");

  await user.selectOptions(
    screen.getByRole("combobox", { name: "Machines shown" }),
    "laptop",
  );

  expect(within(yours).getAllByRole("listitem")).toHaveLength(1);
  expect(within(yours).getByText("shop")).toBeInTheDocument();
  expect(document.title).toBe("(1) Régie");
  expect(screen.getByText("1 open session")).toBeInTheDocument();
});

it("marks in the picker a machine that is offline", async () => {
  hubAnswers({ machines: [desk, { ...laptop, online: false }] });
  renderApp("/");

  const picker = await screen.findByRole("combobox", {
    name: "Machines shown",
  });
  expect(
    within(picker).getByRole("option", { name: "laptop (offline)" }),
  ).toBeInTheDocument();
  expect(within(picker).getByRole("option", { name: "desk" })).toBeVisible();
});

it("leads to the terminal of the sessions that run in one", async () => {
  hubAnswers({
    sessions: {
      m1: [
        session({ id: "a", status: "waiting", terminalId: "t1" }),
        session({ id: "b", pid: 200, name: "shop", terminalId: "t2" }),
        session({ id: "c", pid: 300, name: "site", status: "waiting" }),
      ],
    },
  });
  renderApp("/");

  expect(
    await screen.findByRole("link", { name: "Answer bank" }),
  ).toHaveAttribute("href", "/machines/m1/terminals/t1");
  expect(
    screen.getByRole("link", { name: "Open the terminal of shop" }),
  ).toHaveAttribute("href", "/machines/m1/terminals/t2");
  expect(screen.queryByRole("link", { name: "Answer site" })).toBeNull();
});
