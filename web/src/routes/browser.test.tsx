import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, delay, http } from "msw";
import { expect, it } from "vitest";
import { desk, hubAnswers, laptop } from "@/test/hub";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";

const space = {
  id: "s1",
  project: "shop",
  name: "tenant",
  kept: true,
  yours: false,
  url: "http://localhost:3000/orders",
};

type Sized = typeof space & { width?: number; height?: number };

function browserAnswers(first: Sized = space) {
  let current = first;
  const actions: unknown[] = [];
  hubAnswers({ spaces: { m1: [first] } });
  server.use(
    http.get("*/api/machines/m1/browser", () =>
      HttpResponse.json({ spaces: [current] }),
    ),
    http.get("*/api/machines/m1/browser/s1/picture", async ({ request }) => {
      if (new URL(request.url).searchParams.get("after") !== "0")
        await delay("infinite");
      return HttpResponse.json({ at: 7, jpeg: "anBlZw==" });
    }),
    http.post("*/api/machines/m1/browser/s1/actions", async ({ request }) => {
      const action = (await request.json()) as { do: string };
      actions.push(action);
      if (action.do === "take") current = { ...current, yours: true };
      if (action.do === "give") current = { ...current, yours: false };
      return new HttpResponse(null, { status: 204 });
    }),
  );
  return actions;
}

it("lists the spaces of the machines shown, and nothing when there is none", async () => {
  hubAnswers({
    machines: [desk, laptop],
    spaces: {
      m1: [space],
      m2: [{ ...space, id: "s2", kept: false, url: "about:blank" }],
    },
  });
  const user = userEvent.setup();
  renderApp("/");

  const list = await screen.findByRole("list", { name: "Shared browser" });
  await waitFor(() =>
    expect(within(list).getAllByRole("listitem")).toHaveLength(2),
  );
  const [first, second] = within(list).getAllByRole("listitem");
  expect(first).toHaveTextContent(/shop · tenant.*localhost:3000.*desk/);
  expect(second).toHaveTextContent(/shop · throwaway.*blank page.*laptop/);

  hubAnswers({ machines: [desk, laptop] });
  await user.selectOptions(
    screen.getByRole("combobox", { name: "Machines shown" }),
    "laptop",
  );
  expect(within(list).getAllByRole("listitem")).toHaveLength(1);
});

it("shows the page live and drives it once control is taken", async () => {
  const actions = browserAnswers();
  const user = userEvent.setup();
  renderApp("/machines/m1/browser/s1");

  const picture = await screen.findByRole("img", {
    name: "Page of shop · tenant",
  });
  expect(picture).toHaveAttribute("src", "data:image/jpeg;base64,anBlZw==");
  expect(screen.getByRole("status")).toHaveTextContent("Live");
  await user.click(picture);
  expect(screen.queryByRole("textbox")).toBeNull();
  expect(actions).toEqual([]);

  await user.click(screen.getByRole("button", { name: "Take control" }));
  const text = await screen.findByRole("textbox", {
    name: "Text to write in the page",
  });
  picture.getBoundingClientRect = () => new DOMRect(0, 0, 200, 100);
  fireEvent.pointerDown(picture, { clientX: 50, clientY: 80, isPrimary: true });
  fireEvent.pointerUp(picture, { clientX: 50, clientY: 80 });
  await user.type(text, "hello{Enter}");
  await user.click(screen.getByRole("button", { name: "Enter" }));
  await user.type(
    screen.getByRole("textbox", { name: "Go to an address" }),
    "localhost:3000/a{Enter}",
  );
  await waitFor(() =>
    expect(actions).toEqual([
      { do: "take" },
      { do: "click", x: 0.25, y: 0.8 },
      { do: "text", value: "hello" },
      { do: "key", value: "Enter" },
      { do: "open", value: "http://localhost:3000/a" },
    ]),
  );
  expect(text).toHaveValue("");

  await user.click(screen.getByRole("button", { name: "Give control back" }));
  expect(
    await screen.findByRole("button", { name: "Take control" }),
  ).toBeInTheDocument();
});

it("changes the size of the page, to a usual one or to any other", async () => {
  const actions = browserAnswers({ ...space, width: 1280, height: 720 });
  const user = userEvent.setup();
  renderApp("/machines/m1/browser/s1");

  await user.click(await screen.findByRole("button", { name: "Take control" }));
  const sizes = await screen.findByRole("combobox", { name: "Page size" });
  expect(sizes).toHaveDisplayValue("1280 × 720");
  await user.selectOptions(sizes, "Phone · 390 × 844");
  await user.selectOptions(sizes, "Other size…");
  await user.selectOptions(sizes, "1280 × 720");
  expect(screen.queryByRole("textbox", { name: "Width" })).toBeNull();
  await user.selectOptions(sizes, "Other size…");
  const width = screen.getByRole("textbox", { name: "Width" });
  await user.clear(width);
  await user.type(width, "20");
  expect(screen.getByRole("button", { name: "Apply" })).toBeDisabled();
  await user.type(width, "00{Enter}");

  await waitFor(() =>
    expect(actions.slice(1)).toEqual([
      { do: "size", width: 390, height: 844 },
      { do: "size", width: 2000, height: 720 },
    ]),
  );
});

it("offers no size with a shared browser that does not tell its own", async () => {
  browserAnswers({ ...space, yours: true });
  renderApp("/machines/m1/browser/s1");

  await screen.findByRole("button", { name: "Give control back" });
  expect(screen.queryByRole("combobox", { name: "Page size" })).toBeNull();
});

it("scrolls the page with a finger and types with the keyboard", async () => {
  const actions = browserAnswers({ ...space, yours: true });
  renderApp("/machines/m1/browser/s1");
  const picture = await screen.findByRole("img");
  await screen.findByRole("button", { name: "Give control back" });
  picture.getBoundingClientRect = () => new DOMRect(0, 0, 200, 100);

  fireEvent.pointerDown(picture, {
    clientX: 100,
    clientY: 90,
    isPrimary: true,
  });
  const touch = { clientX: 100, pointerType: "touch", isPrimary: true };
  fireEvent.pointerMove(picture, { ...touch, clientY: 85 });
  fireEvent.pointerMove(picture, { ...touch, clientY: 40 });
  fireEvent.pointerUp(picture, { ...touch, clientY: 40 });
  fireEvent.pointerDown(picture, {
    clientX: 100,
    clientY: 90,
    isPrimary: true,
  });
  fireEvent.pointerCancel(picture);
  fireEvent.pointerUp(picture, { clientX: 10, clientY: 90 });
  fireEvent.keyDown(picture, { key: "a" });
  fireEvent.keyDown(picture, { key: "PageDown" });
  fireEvent.keyDown(picture, { key: "r", ctrlKey: true });
  fireEvent.keyDown(picture, {
    key: "@",
    ctrlKey: true,
    altKey: true,
    modifierAltGraph: true,
  });
  fireEvent.keyDown(picture, { key: "Tab", shiftKey: true });
  fireEvent.pointerDown(picture, { button: 2, isPrimary: true });
  fireEvent.pointerUp(picture, { button: 2, isPrimary: true });

  await waitFor(() => expect(actions).toHaveLength(5));
  expect(actions.slice(1)).toEqual([
    { do: "text", value: "a" },
    { do: "key", value: "PageDown" },
    { do: "text", value: "@" },
    { do: "key", value: "Shift+Tab" },
  ]);
  expect(actions[0]).toMatchObject({ x: 0.5, y: 0.9 });
});

it("lets a finger move the enlarged view instead of the page", async () => {
  const actions = browserAnswers({ ...space, yours: true });
  const user = userEvent.setup();
  renderApp("/machines/m1/browser/s1");
  const picture = await screen.findByRole("img");
  const page = await screen.findByRole("button", { name: "Scroll the page" });
  const view = screen.getByRole("button", { name: "Move the view" });
  expect(page).toHaveAttribute("aria-pressed", "true");
  expect(picture).toHaveClass("touch-pan-x");

  await user.click(screen.getByRole("button", { name: "Enlarge" }));
  expect(view).toHaveAttribute("aria-pressed", "true");
  expect(picture).not.toHaveClass("touch-pan-x");
  const touch = { clientX: 100, pointerType: "touch", isPrimary: true };
  fireEvent.pointerDown(picture, { ...touch, clientY: 90 });
  fireEvent.pointerMove(picture, { ...touch, clientY: 40 });
  fireEvent.pointerUp(picture, { ...touch, clientY: 40 });
  expect(actions).toEqual([]);

  await user.click(page);
  expect(picture).toHaveClass("touch-pan-x");
  await user.click(screen.getByRole("button", { name: "Reduce" }));
  expect(page).toHaveAttribute("aria-pressed", "true");
});

it("says when the session has taken control back, and when the space closes", async () => {
  browserAnswers({ ...space, yours: true });
  server.use(
    http.post("*/api/machines/m1/browser/s1/actions", () =>
      HttpResponse.json({ error: "take control first" }, { status: 409 }),
    ),
  );
  const user = userEvent.setup();
  const { unmount } = renderApp("/machines/m1/browser/s1");
  await user.type(
    await screen.findByRole("textbox", { name: "Text to write in the page" }),
    "long message{Enter}",
  );
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "The session has control again.",
  );
  expect(
    screen.getByRole("textbox", { name: "Text to write in the page" }),
  ).toHaveValue("long message");
  unmount();

  server.use(
    http.get("*/api/machines/m1/browser/s1/picture", () =>
      HttpResponse.json({ error: "no such space" }, { status: 404 }),
    ),
  );
  renderApp("/machines/m1/browser/s1");
  await waitFor(() =>
    expect(screen.getByRole("status")).toHaveTextContent(
      "This space is closed.",
    ),
  );
  expect(screen.queryByRole("button", { name: /control/ })).toBeNull();
});
