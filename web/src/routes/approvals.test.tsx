import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { beforeEach, expect, it, vi } from "vitest";
import { passkey } from "@/lib/passkey";
import { hubAnswers } from "@/test/hub";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";

const request = {
  id: "a1",
  action: "push",
  project: "shop",
  branch: "feat/two",
  commit: "0123456789abcdef",
  base: "origin/main",
  title: "feat: two",
  askedAt: new Date(Date.now() - 150_000).toISOString(),
};
const whole = {
  ...request,
  body: "",
  checks: "all tests pass",
  commitCount: 1,
  fileCount: 1,
  replaces: 0,
  commits: [{ hash: "0123456", subject: "feat: two" }],
  diff: {
    text: "diff --git a/two.txt b/two.txt\n--- /dev/null\n+++ b/two.txt\n@@ -0,0 +1 @@\n+two lines\n",
  },
};
let answers: unknown[];

function answersWith(status: number) {
  server.use(
    http.post(
      "*/api/machines/m1/approvals/a1/answer",
      async ({ request: sent }) => {
        answers.push(await sent.json());
        return HttpResponse.json({}, { status });
      },
    ),
  );
}

beforeEach(() => {
  answers = [];
  hubAnswers({ approvals: { m1: [request] } });
  server.use(
    http.get("*/api/machines/m1/approvals/a1", () => HttpResponse.json(whole)),
    // An agent that does not know the checks yet.
    http.get("*/api/machines/m1/approvals/a1/checks", () =>
      HttpResponse.json({}, { status: 404 }),
    ),
  );
});

it("shows the checks apart from what the session tells, with the log of a failure", async () => {
  const check = { commit: "0123456789abcdef", light: false, tookMs: 65_000 };
  server.use(
    http.get("*/api/machines/m1/approvals/a1/checks", () =>
      HttpResponse.json({
        checks: [
          { ...check, name: "vet", light: true, state: "passed" },
          { ...check, name: "race", state: "failed" },
          { ...check, name: "lint", state: "" },
        ],
      }),
    ),
    http.get("*/api/machines/m1/approvals/a1/checks/1/log", () =>
      HttpResponse.json({ text: "FAIL internal/hub", cut: true }),
    ),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/approvals/a1");

  const list = await screen.findByRole("list", { name: "Checked by Régie" });
  const rows = within(list).getAllByRole("listitem");
  expect(rows.map((row) => row.textContent)).toEqual([
    "vet 1 commit passed",
    "race 1m 5s failed",
    "lint  not run",
  ]);
  await user.click(within(list).getByText("race"));
  expect(await screen.findByText("FAIL internal/hub")).toBeVisible();
  expect(screen.getByText("Only the end of the log.")).toBeVisible();
});

it("opens a request from the first page and sends a yes after a second press", async () => {
  answersWith(200);
  const user = userEvent.setup();
  renderApp("/");

  const list = await screen.findByRole("list", { name: "To approve" });
  expect(list).toHaveTextContent("shop · feat/two");
  await user.click(within(list).getByRole("link"));

  expect(await screen.findByText("all tests pass")).toBeVisible();
  expect(screen.getByText("two lines")).toBeVisible();
  await user.type(screen.getByRole("textbox"), "go ");
  await user.click(screen.getByRole("button", { name: "Yes" }));
  expect(answers).toEqual([]);
  await user.click(screen.getByRole("button", { name: "Confirm the push" }));

  expect(
    await screen.findByText("Yes sent to the session, for this commit only."),
  ).toBeVisible();
  expect(answers).toEqual([{ yes: true, word: "go" }]);
  expect(screen.queryByRole("button", { name: "No" })).toBeNull();
});

it("says that the results of the checks could not be read", async () => {
  server.use(
    http.get("*/api/machines/m1/approvals/a1/checks", () =>
      HttpResponse.json({}, { status: 503 }),
    ),
  );
  renderApp("/machines/m1/approvals/a1");
  expect(
    await screen.findByText("The results could not be read."),
  ).toBeVisible();
});

it("sends a no at once", async () => {
  answersWith(200);
  const user = userEvent.setup();
  renderApp("/machines/m1/approvals/a1");
  await user.click(await screen.findByRole("button", { name: "No" }));
  expect(await screen.findByText("No sent to the session.")).toBeVisible();
  expect(answers).toEqual([{ yes: false, word: "" }]);
});

it("takes no other answer once the branch has changed", async () => {
  answersWith(409);
  const user = userEvent.setup();
  renderApp("/machines/m1/approvals/a1");
  await user.click(await screen.findByRole("button", { name: "Yes" }));
  await user.click(screen.getByRole("button", { name: "Confirm the push" }));
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "Nothing was accepted.",
  );
  expect(screen.queryByRole("button", { name: "Yes" })).toBeNull();
});

it("warns beside the buttons of what the reader does not see", async () => {
  server.use(
    http.get("*/api/machines/m1/approvals/a1", () =>
      HttpResponse.json({
        ...whole,
        commitCount: 240,
        fileCount: 12,
        replaces: 3,
        diff: { ...whole.diff, cut: true },
      }),
    ),
  );
  answersWith(410);
  const user = userEvent.setup();
  renderApp("/machines/m1/approvals/a1");
  expect(
    await screen.findByText(/3 commits will disappear from the remote branch/),
  ).toBeVisible();
  expect(screen.getByText(/Files shown: 1 of 12/)).toBeVisible();
  expect(screen.getByRole("heading", { name: "240 commits" })).toBeVisible();
  await user.click(screen.getByRole("button", { name: "No" }));
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "This request already has an answer.",
  );
});

it("shows an admin command to copy and tells the session once it was run", async () => {
  const admin = {
    ...request,
    action: "admin",
    title: "Install gcc",
    branch: "",
    commit: "",
    base: "",
  };
  hubAnswers({ approvals: { m1: [admin] } });
  server.use(
    http.get("*/api/machines/m1/approvals/a1", () =>
      HttpResponse.json({
        ...admin,
        body: "SQLite needs it",
        command: "sudo apt-get install gcc",
        checks: "",
        commitCount: 0,
        fileCount: 0,
        replaces: 0,
        commits: [],
        diff: { text: "" },
      }),
    ),
  );
  answersWith(200);
  const user = userEvent.setup();
  renderApp("/");

  const list = await screen.findByRole("list", { name: "To approve" });
  await user.click(within(list).getByRole("link", { name: /Install gcc/ }));
  expect(await screen.findByText("sudo apt-get install gcc")).toBeVisible();
  const reason = screen.getByText("SQLite needs it");
  expect(
    reason.compareDocumentPosition(
      screen.getByText("sudo apt-get install gcc"),
    ),
  ).toBe(Node.DOCUMENT_POSITION_FOLLOWING);
  expect(screen.queryByText("Branch")).toBeNull();
  expect(screen.queryByRole("heading", { name: /commit/ })).toBeNull();

  await user.click(screen.getByRole("button", { name: "Copy the command" }));
  expect(await screen.findByText("Copied.")).toBeVisible();
  expect(await navigator.clipboard.readText()).toBe("sudo apt-get install gcc");

  await user.click(screen.getByRole("button", { name: "Done" }));
  expect(answers).toEqual([]);
  await user.click(screen.getByRole("button", { name: "Confirm: I ran it" }));
  expect(
    await screen.findByText("The session knows that you ran the command."),
  ).toBeVisible();
  expect(answers).toEqual([{ yes: true, word: "" }]);
});

it("runs an action only after the passkey, and says when it was not shown", async () => {
  const action = {
    ...request,
    action: "action",
    title: "Reload the proxy",
    branch: "",
    commit: "",
    base: "",
    passkey: true,
  };
  const sent: unknown[] = [];
  answersWith(200);
  server.use(
    http.get("*/api/machines/m1/approvals/a1", () =>
      HttpResponse.json({
        ...action,
        body: "To go back: restore the old file",
        command: "systemctl reload caddy",
        folder: "/srv/prod/shop",
        checks: "",
        seal: "s1",
        commitCount: 0,
        fileCount: 0,
        replaces: 0,
        commits: [],
        diff: { text: "" },
      }),
    ),
    http.post(
      "*/api/machines/m1/approvals/a1/passkey/begin",
      async ({ request: asked }) => {
        sent.push(await asked.json());
        return HttpResponse.json({ publicKey: { challenge: "c" } });
      },
    ),
    http.post(
      "*/api/machines/m1/approvals/a1/passkey/finish",
      async ({ request: asked }) => {
        sent.push(await asked.json());
        return HttpResponse.json({});
      },
    ),
  );
  const prompt = vi
    .spyOn(passkey, "get")
    .mockRejectedValueOnce(new DOMException("closed", "NotAllowedError"))
    .mockResolvedValueOnce({ id: "k" });
  const user = userEvent.setup();
  renderApp("/machines/m1/approvals/a1");

  expect(await screen.findByText("systemctl reload caddy")).toBeVisible();
  expect(screen.getByText("To go back: restore the old file")).toBeVisible();
  expect(screen.getByText("/srv/prod/shop")).toBeVisible();
  expect(screen.queryByText("Branch")).toBeNull();
  const yes = { name: "Yes, with my passkey" };
  await user.click(screen.getByRole("button", yes));
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "The passkey was not confirmed. Nothing was accepted.",
  );
  await user.click(screen.getByRole("button", yes));
  expect(
    await screen.findByText("Yes sent to the session, for this command only."),
  ).toBeVisible();
  expect(prompt).toHaveBeenCalledWith({ challenge: "c" });
  const asked = { word: "", seal: "s1" };
  expect(sent).toEqual([asked, asked, { id: "k" }]);
  expect(answers).toEqual([]);
});
