import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { expect, it } from "vitest";
import { hubAnswers } from "@/test/hub";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";

const at = new Date().toISOString();

function filesAnswer() {
  const folders: Record<string, unknown[]> = {
    "": [
      { name: "web", folder: true, at },
      { name: "notes.txt", size: 2048, at },
    ],
    web: [{ name: "app.ts", size: 10, at }],
  };
  const sent: string[] = [];
  hubAnswers();
  server.use(
    http.get("*/api/machines/m1/projects/shop/files", ({ request }) =>
      HttpResponse.json({
        entries: folders[new URL(request.url).searchParams.get("at") ?? ""],
      }),
    ),
    http.get("*/api/machines/m1/projects/shop/file", ({ request }) =>
      HttpResponse.text(
        new URL(request.url).searchParams.get("at") === "web/app.ts"
          ? "let a;\nlet b;\n"
          : "x\n".repeat(500),
      ),
    ),
    http.post("*/api/machines/m1/projects/shop/file", ({ request }) => {
      const to = new URL(request.url).searchParams.get("at") ?? "";
      if (to === "web/app.ts") return new HttpResponse(null, { status: 409 });
      sent.push(to);
      return new HttpResponse(null, { status: 204 });
    }),
  );
  return sent;
}

it("goes through the folders of a project and back", async () => {
  filesAnswer();
  const user = userEvent.setup();
  renderApp("/machines/m1/files/shop");

  const list = await screen.findByRole("list", { name: "shop" });
  expect(within(list).getAllByRole("link")).toHaveLength(2);
  await user.click(within(list).getByRole("link", { name: "web" }));
  await user.click(await screen.findByRole("link", { name: /app\.ts/ }));
  expect(await screen.findByText("let b;")).toBeVisible();
  expect(screen.getByRole("button", { name: "Download" })).toBeVisible();

  await user.click(screen.getByRole("button", { name: "Back" }));
  await user.click(await screen.findByRole("button", { name: "Back" }));
  await user.click(await screen.findByRole("link", { name: /notes\.txt/ }));
  await user.click(
    await screen.findByRole("button", { name: "Read on (100 lines)" }),
  );
  expect(
    screen.queryByRole("button", { name: /Read on/ }),
  ).not.toBeInTheDocument();
});

it("sends files and says which one was already there", async () => {
  const sent = filesAnswer();
  const user = userEvent.setup();
  renderApp("/machines/m1/files/shop?at=web");

  await screen.findByRole("link", { name: /app\.ts/ });
  await user.upload(screen.getByLabelText("Choose files"), [
    new File(["a"], "app.ts"),
    new File(["b"], "photo.png"),
  ]);
  expect(await screen.findByText("1 file sent")).toBeVisible();
  expect(screen.getByRole("alert")).toHaveTextContent(
    "app.ts is already here: it was not replaced.",
  );
  expect(sent).toEqual(["web/photo.png"]);
});

it("searches the files and opens one at the line found", async () => {
  filesAnswer();
  const asked: string[] = [];
  server.use(
    http.get("*/api/machines/m1/projects/shop/search", ({ request }) => {
      const text = new URL(request.url).searchParams.get("for") ?? "";
      asked.push(text);
      return HttpResponse.json({
        matches:
          text === "none"
            ? []
            : [
                { file: "web/app.ts", line: 2, text: "let b;" },
                { file: "notes.txt", line: 450, text: "x" },
              ],
      });
    }),
  );
  const user = userEvent.setup();
  renderApp("/machines/m1/files/shop");

  const field = await screen.findByRole("searchbox", {
    name: "Search in the files",
  });
  await user.type(field, "  404 {Enter}");
  const file = await screen.findByRole("region", { name: "web/app.ts" });
  await user.click(within(file).getByRole("link", { name: /let b;/ }));
  expect(
    (await screen.findByText("let b;")).closest("[aria-current=true]"),
  ).not.toBeNull();

  await user.click(screen.getByRole("button", { name: "Back" }));
  await user.click(await screen.findByRole("link", { name: /450/ }));
  await screen.findByText("450");
  expect(screen.queryByRole("button", { name: /Read on/ })).toBeNull();
  expect(screen.queryByText("249")).toBeNull();
  await user.click(screen.getByRole("button", { name: /Read before/ }));
  expect(screen.getByText("249")).toBeVisible();

  await user.click(screen.getByRole("button", { name: "Back" }));
  const again = await screen.findByRole("searchbox");
  await user.clear(again);
  await user.type(again, "none{Enter}");
  expect(await screen.findByText("No line holds this text.")).toBeVisible();
  expect(asked).toEqual(["404", "none"]);
});
