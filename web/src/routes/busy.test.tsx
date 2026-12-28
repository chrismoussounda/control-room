import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { beforeEach, expect, it } from "vitest";
import { desk, hubAnswers, laptop } from "@/test/hub";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";

let states: Record<string, { busy: boolean; since?: string }>;
let refuses: string | undefined;
let page: ReturnType<typeof renderApp>;

beforeEach(() => {
  states = { m1: { busy: false }, m2: { busy: false } };
  refuses = undefined;
});

function open(machines: (typeof desk)[]) {
  hubAnswers({ machines });
  server.use(
    http.get("*/api/journal", () => HttpResponse.json({ entries: [] })),
    http.get("*/api/machines/:machine/busy", ({ params }) =>
      HttpResponse.json(states[String(params.machine)]),
    ),
    http.put("*/api/machines/:machine/busy", async ({ params, request }) => {
      const machine = String(params.machine);
      if (machine === refuses) return new HttpResponse(null, { status: 503 });
      const { busy } = (await request.json()) as { busy: boolean };
      states[machine] = busy
        ? { busy, since: new Date(Date.now() - 12.5 * 60_000).toISOString() }
        : { busy };
      return HttpResponse.json(states[machine]);
    }),
  );
  page = renderApp("/machines");
}

const button = async (name: string) => {
  const found = await screen.findByRole("button", { name });
  await waitFor(() => expect(found).toBeEnabled());
  return found;
};

it("tells every connected machine that you are busy, then back", async () => {
  open([desk, laptop]);
  const user = userEvent.setup();

  await user.click(await button("I'm busy"));
  expect(await screen.findByText(/^Busy: 12 min/)).toBeInTheDocument();
  expect(states.m1.busy && states.m2.busy).toBe(true);

  await user.click(await button("I'm back"));
  await button("I'm busy");
  expect(states).toEqual({ m1: { busy: false }, m2: { busy: false } });
});

it("names the machines that took the change when another did not", async () => {
  open([desk, laptop]);
  refuses = "m2";
  const user = userEvent.setup();

  await user.click(await button("I'm busy"));

  expect(await screen.findByRole("alert")).toHaveTextContent(
    "Not every machine took the change.",
  );
  expect(screen.getByText("Busy on desk only.")).toBeInTheDocument();

  await user.click(await button("I'm back"));
  await button("I'm busy");
  expect(states.m1).toEqual({ busy: false });
});

it("cannot be changed while no machine is connected", async () => {
  open([{ ...desk, online: false }]);

  expect(await screen.findByText("No machine is connected.")).toBeVisible();
  expect(screen.getByRole("button", { name: "I'm busy" })).toBeDisabled();
});

it("lists what was done while you were away, the latest first", async () => {
  open([desk, laptop]);
  const entry = { session: "s1", cwd: "C:\\projects\\bank" };
  server.use(
    http.get("*/api/machines/:machine/absence", ({ params }) =>
      HttpResponse.json({
        entries: [
          params.machine === "m1"
            ? {
                ...entry,
                at: "2026-12-28T01:00:00Z",
                kind: "held",
                detail: "git push",
              }
            : {
                ...entry,
                at: "2026-12-28T02:00:00Z",
                kind: "outcome",
                detail: "Chose carnet.txt\nIt fits notes better",
              },
        ],
      }),
    ),
  );

  const list = await screen.findByRole("list", { name: "While you were away" });
  await waitFor(() =>
    expect(within(list).getAllByRole("listitem")).toHaveLength(2),
  );
  const [last, first] = within(list).getAllByRole("listitem");
  expect(last).toHaveTextContent("Answer after that");
  expect(last).toHaveTextContent("It fits notes better");
  expect(first).toHaveTextContent("Command held back");
  expect(first).toHaveTextContent("git push");
  expect(within(first).getByRole("link", { name: "bank" })).toHaveAttribute(
    "href",
    "/machines/m1/sessions/s1",
  );
});

it("names the offline machines, which the change does not reach", async () => {
  open([desk, { ...laptop, online: false }]);

  expect(
    await screen.findByText("Offline, keeps its state: laptop."),
  ).toBeInTheDocument();
});

it("says when the journal of a machine could not be read", async () => {
  open([desk]);
  server.use(
    http.get(
      "*/api/machines/:machine/absence",
      () => new HttpResponse(null, { status: 500 }),
    ),
  );

  expect(await screen.findByRole("alert")).toHaveTextContent(
    "The journal of a machine could not be read.",
  );
});

it("keeps the change when an older answer comes in after it", async () => {
  let answerLate = () => {};
  let asked = 0;
  open([desk]);
  const { queryClient } = page;
  const user = userEvent.setup();
  const start = await button("I'm busy");
  server.use(
    http.get("*/api/machines/:machine/busy", async () => {
      asked++;
      await new Promise<void>((resolve) => (answerLate = resolve));
      return HttpResponse.json({ busy: false });
    }),
  );
  void queryClient.refetchQueries({ queryKey: ["busy", "m1"] });
  await waitFor(() => expect(asked).toBe(1));

  await user.click(start);
  await button("I'm back");
  answerLate();
  await new Promise((resolve) => setTimeout(resolve, 50));

  expect(screen.getByRole("button", { name: "I'm back" })).toBeInTheDocument();
});
