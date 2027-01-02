import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { beforeEach, expect, it } from "vitest";
import { hubAnswers } from "@/test/hub";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";

const minutesAgo = (minutes: number) =>
  new Date(Date.now() - minutes * 60_000).toISOString();

const job = {
  id: "j1",
  what: "web tests",
  memory: 700 * 1024 ** 2,
  needs: [] as string[],
  running: true,
  first: false,
  since: minutesAgo(2.5),
};
const walk = {
  ...job,
  id: "j2",
  what: "screen walk",
  memory: 0,
  needs: ["phone"],
  running: false,
};
const build = {
  ...job,
  id: "j/3",
  what: "app build",
  disk: 2 * 1024 ** 3,
  running: false,
};

beforeEach(() => {
  server.use(
    http.get("*/api/journal", () => HttpResponse.json({ entries: [] })),
  );
});

it("shows the heavy jobs of a machine and puts one that waits first", async () => {
  hubAnswers({ jobs: { m1: [job, walk, build] } });
  const asked: string[] = [];
  server.use(
    http.post("*/api/machines/m1/turns/:id/first", ({ params }) => {
      asked.push(String(params.id));
      hubAnswers({ jobs: { m1: [job, { ...build, first: true }, walk] } });
      return new HttpResponse(null, { status: 204 });
    }),
  );
  const user = userEvent.setup();
  renderApp("/machines");

  const list = await screen.findByRole("list", { name: "Heavy jobs of desk" });
  const rows = () => within(list).getAllByRole("listitem");
  expect(rows()[0]).toHaveTextContent("web tests");
  expect(rows()[0]).toHaveTextContent("Running: 2 min");
  expect(rows()[0]).toHaveTextContent("700 MB");
  expect(rows()[1]).toHaveTextContent("Waiting: 2 min");
  expect(rows()[1]).toHaveTextContent("phone");
  expect(rows()[2]).toHaveTextContent("2 GB of disk");
  const buttons = () =>
    within(list)
      .getAllByRole("button")
      .map((button) => button.getAttribute("aria-label"));
  expect(buttons()).toEqual(["Put first: screen walk", "Put first: app build"]);

  await user.click(
    within(list).getByRole("button", { name: "Put first: app build" }),
  );
  await waitFor(() => expect(rows()[1]).toHaveTextContent("app build"));
  expect(asked.map(decodeURIComponent)).toEqual(["j/3"]);
  expect(buttons()).toEqual(["Put first: screen walk"]);
});

const refuseWith = (status: number) =>
  server.use(
    http.post(
      "*/api/machines/m1/turns/:id/first",
      () => new HttpResponse(null, { status }),
    ),
  );

it("says when the order could not be changed, until the list changes", async () => {
  hubAnswers({ jobs: { m1: [walk, build] } });
  refuseWith(502);
  const user = userEvent.setup();
  const { queryClient } = renderApp("/machines");

  await user.click(
    await screen.findByRole("button", { name: "Put first: app build" }),
  );
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "The order could not be changed.",
  );
  await queryClient.refetchQueries();
  expect(screen.getByRole("alert")).toBeVisible();

  hubAnswers({ jobs: { m1: [{ ...walk, running: true }, build] } });
  await queryClient.refetchQueries();
  await waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
});

it("only refreshes the list when the job has started meanwhile", async () => {
  hubAnswers({ jobs: { m1: [walk, build] } });
  refuseWith(404);
  const user = userEvent.setup();
  renderApp("/machines");

  const button = await screen.findByRole("button", {
    name: "Put first: app build",
  });
  hubAnswers({ jobs: { m1: [walk, { ...build, running: true }] } });
  await user.click(button);
  await waitFor(() => expect(button).not.toBeInTheDocument());
  expect(screen.queryByRole("alert")).toBeNull();
});

it("stops a running job at the second press", async () => {
  hubAnswers({ jobs: { m1: [{ ...job, stoppable: true }, walk] } });
  const asked: string[] = [];
  server.use(
    http.post("*/api/machines/m1/turns/:id/stop", ({ params }) => {
      asked.push(String(params.id));
      hubAnswers({ jobs: { m1: [walk] } });
      return new HttpResponse(null, { status: 204 });
    }),
  );
  const user = userEvent.setup();
  renderApp("/machines");

  await user.click(
    await screen.findByRole("button", { name: "Stop: web tests" }),
  );
  expect(asked).toEqual([]);
  expect(screen.queryByRole("button", { name: /^Stop: / })).toBeNull();
  await user.click(
    screen.getByRole("button", { name: "Confirm stop: web tests" }),
  );
  await waitFor(() => expect(screen.queryByText("web tests")).toBeNull());
  expect(asked).toEqual(["j1"]);
});

it("says when a job could not be stopped", async () => {
  hubAnswers({ jobs: { m1: [{ ...job, stoppable: true }] } });
  server.use(
    http.post(
      "*/api/machines/m1/turns/:id/stop",
      () => new HttpResponse(null, { status: 500 }),
    ),
  );
  const user = userEvent.setup();
  renderApp("/machines");
  await user.click(
    await screen.findByRole("button", { name: "Stop: web tests" }),
  );
  await user.click(
    screen.getByRole("button", { name: "Confirm stop: web tests" }),
  );
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "The job could not be stopped.",
  );
});

it("cuts a long command and keeps the whole of it one press away", async () => {
  const what = `npx eslint ${"src/some/file.ts ".repeat(250)}src/last.ts`;
  hubAnswers({ jobs: { m1: [{ ...job, what }] } });
  const user = userEvent.setup();
  renderApp("/machines");

  const whole = await screen.findByText(what);
  expect(whole).not.toBeVisible();
  expect(screen.queryByRole("button", { name: /^Stop/ })).toBeNull();
  await user.click(screen.getByText("Full command"));
  expect(whole).toBeVisible();
});

it("shows nothing without a job", async () => {
  hubAnswers();
  renderApp("/machines");
  await screen.findByText("Online");
  expect(screen.queryByText("Heavy jobs")).toBeNull();
});
