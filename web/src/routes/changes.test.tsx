import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { expect, it } from "vitest";
import { hubAnswers } from "@/test/hub";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";

const diff = `diff --git a/app.ts b/app.ts
--- a/app.ts
+++ b/app.ts
@@ -1 +1 @@
-let a;
+let b;
diff --git a/photo.png b/photo.png
new file
Binary file
`;

function changesAnswer(places: unknown[], checkouts = 3) {
  const asked: string[] = [];
  hubAnswers();
  server.use(
    http.get("*/api/machines/m1/projects/shop/changes", () =>
      HttpResponse.json({ places, checkouts }),
    ),
    http.get("*/api/machines/m1/projects/shop/changes/diff", ({ request }) => {
      asked.push(new URL(request.url).searchParams.get("at") ?? "");
      return HttpResponse.json({ text: diff, hidden: 2 });
    }),
  );
  return asked;
}

it("shows the changes of a worktree once it is opened", async () => {
  const asked = changesAnswer([
    { folder: "C:\\work\\shop", branch: "main", files: 1 },
    { folder: "C:\\trees\\pay", branch: "feat/pay", files: 4 },
    { folder: "C:\\trees\\slow", branch: "feat/slow", files: 0, unread: true },
  ]);
  const user = userEvent.setup();
  renderApp("/machines/m1/changes/shop");

  const places = within(
    await screen.findByRole("list", { name: "Changes not committed" }),
  ).getAllByRole("listitem");
  expect(places).toHaveLength(3);
  expect(places[2]).toHaveTextContent("could not be read in time");
  expect(asked).toEqual([]);

  await user.click(within(places[1]!).getByText("feat/pay"));
  await user.click(await screen.findByText("app.ts"));
  expect(screen.getByText("let b;")).toBeVisible();
  expect(screen.getByText(/2 files are not shown/)).toBeVisible();
  expect(asked).toEqual(["C:\\trees\\pay"]);
});

it("opens the only place by itself, and reads again on demand", async () => {
  const asked = changesAnswer([{ folder: "/work/shop", files: 2 }]);
  const user = userEvent.setup();
  renderApp("/machines/m1/changes/shop");

  await screen.findByText("photo.png");
  await user.click(await screen.findByRole("button", { name: "Read again" }));
  await screen.findByRole("button", { name: "Read again" });
  await expect.poll(() => asked).toHaveLength(2);
});

it("tells when everything is committed", async () => {
  changesAnswer([]);
  renderApp("/machines/m1/changes/shop");
  expect(await screen.findByText("Everything is committed.")).toBeVisible();
});

it("does not say so of a project without a repository", async () => {
  changesAnswer([], 0);
  renderApp("/machines/m1/changes/shop");
  expect(await screen.findByText(/has no Git repository/)).toBeVisible();
});
