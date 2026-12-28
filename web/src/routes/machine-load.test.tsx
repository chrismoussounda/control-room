import { screen, within } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { beforeEach, expect, it } from "vitest";
import { queryKeys } from "@/lib/query-keys";
import { desk, hubAnswers, laptop } from "@/test/hub";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";

const gigabyte = 1024 ** 3;

const session = {
  profile: "claude-3",
  pid: 10,
  id: "s1",
  name: "Checkout page",
  cwd: "C:\\projects\\shop",
  status: "busy",
  startedAt: "2026-12-28T06:00:00Z",
  statusSince: "2026-12-28T06:00:00Z",
  contextTokens: 0,
};

const load = {
  memory: { free: 0.9 * gigabyte, total: 16 * gigabyte },
  disk: { free: 120 * gigabyte, total: 476 * gigabyte },
  sessions: [
    { id: "s1", memory: 2.5 * gigabyte, program: "node.exe" },
    { id: "s2", memory: 300 * 1024 ** 2, program: "go.exe" },
    { id: "closed", memory: 1024 ** 2, program: "bash.exe" },
  ],
};

beforeEach(() => {
  server.use(
    http.get("*/api/journal", () => HttpResponse.json({ entries: [] })),
  );
});

it("shows the room left on a machine and the sessions that use the most", async () => {
  hubAnswers({
    sessions: { m1: [session, { ...session, id: "s2", pid: 11, name: "" }] },
    loads: { m1: load },
  });
  renderApp("/machines");

  const list = await screen.findByRole("list", {
    name: "Memory used by the sessions of desk",
  });
  expect(screen.getByText("922 MB of 16 GB")).toBeInTheDocument();
  expect(screen.getByText("120 GB of 476 GB")).toBeInTheDocument();
  expect(screen.queryByText("The disk is nearly full.")).toBeNull();
  const rows = within(list).getAllByRole("listitem");
  expect(rows).toHaveLength(2);
  expect(rows[0]).toHaveTextContent("shop · node.exe");
  expect(rows[0]).toHaveTextContent("2.5 GB");
  expect(
    within(rows[0]).getByRole("link", { name: "Checkout page" }),
  ).toHaveAttribute("href", "/machines/m1/sessions/s1");
  expect(within(rows[1]).getByRole("link")).toHaveTextContent("shop");
  expect(rows[1]).toHaveTextContent("300 MB");
});

it("warns when the disk is nearly full", async () => {
  hubAnswers({
    loads: {
      m1: { ...load, disk: { ...load.disk, free: 4.7 * gigabyte } },
    },
  });
  renderApp("/machines");

  expect(
    await screen.findByText("The disk is nearly full."),
  ).toBeInTheDocument();
  expect(screen.getByText("4.7 GB of 476 GB")).toBeInTheDocument();
});

it("asks nothing of a machine that is offline, and shows nothing for one that cannot be measured", async () => {
  const asked: string[] = [];
  hubAnswers({ machines: [desk, { ...laptop, online: false }] });
  server.use(
    http.get("*/api/machines/:machine/load", ({ params }) => {
      asked.push(String(params.machine));
      return new HttpResponse(null, { status: 501 });
    }),
  );
  const { queryClient } = renderApp("/machines");

  await screen.findByText("Online");
  await expect
    .poll(() => queryClient.getQueryState(queryKeys.load("m1"))?.status)
    .toBe("error");
  expect(asked).toEqual(["m1"]);
  expect(screen.queryByText("Free memory")).toBeNull();
  expect(screen.queryByRole("alert")).toBeNull();
});

it("hides figures that are no longer refreshed", async () => {
  hubAnswers({ loads: { m1: load } });
  const { queryClient } = renderApp("/machines");
  await screen.findByText("120 GB of 476 GB");

  const key = queryKeys.load("m1");
  queryClient.setQueryData(key, queryClient.getQueryData(key), {
    updatedAt: Date.now() - 60_000,
  });
  await expect.poll(() => screen.queryByText("120 GB of 476 GB")).toBeNull();
});
