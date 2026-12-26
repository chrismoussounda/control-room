import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { beforeEach, expect, it, vi } from "vitest";
import { hubAnswers } from "@/test/hub";
import { renderApp } from "@/test/render-app";
import { channel, server, signedIn } from "@/test/server";

const browser = vi.hoisted(() => ({
  supported: vi.fn(() => true),
  create: vi.fn(() => Promise.resolve({ id: "new-passkey" })),
  get: vi.fn(() => Promise.resolve({ id: "my-passkey" })),
}));
vi.mock("@/lib/passkey", () => ({ passkey: browser }));

beforeEach(() => {
  browser.supported.mockReturnValue(true);
  browser.create.mockClear();
  browser.get.mockClear();
});

it("sends a visitor to the login and lets them in with their passkey", async () => {
  hubAnswers();
  const finished: unknown[] = [];
  server.use(
    signedIn(false),
    http.post("*/api/auth/login/begin", () =>
      HttpResponse.json({ publicKey: { challenge: "abc" } }),
    ),
    http.post("*/api/auth/login/finish", async ({ request }) => {
      finished.push(await request.json());
      server.use(signedIn(true));
      return new HttpResponse(null, { status: 204 });
    }),
  );
  const user = userEvent.setup();
  renderApp("/");

  await user.click(
    await screen.findByRole("button", { name: "Sign in with a passkey" }),
  );

  expect(
    await screen.findByText("No Claude session is open on this machine."),
  ).toBeInTheDocument();
  expect(browser.get).toHaveBeenCalledWith({ challenge: "abc" });
  expect(finished).toEqual([{ id: "my-passkey" }]);
  expect(screen.getByRole("button", { name: "Sign out" })).toBeInTheDocument();
});

it("asks the first device for the code of the hub and says when it is wrong", async () => {
  hubAnswers();
  const codes: unknown[] = [];
  server.use(
    signedIn(false, false),
    http.post("*/api/auth/register/begin", async ({ request }) => {
      const body = (await request.json()) as { code: string };
      codes.push(body.code);
      return body.code === "GOOD-CODE"
        ? HttpResponse.json({ publicKey: { challenge: "new" } })
        : HttpResponse.json({ error: "wrong code" }, { status: 403 });
    }),
    http.post("*/api/auth/register/finish", () => {
      server.use(signedIn(true));
      return new HttpResponse(null, { status: 204 });
    }),
  );
  const user = userEvent.setup();
  renderApp("/login");

  const code = await screen.findByRole("textbox", { name: "One-time code" });
  expect(
    screen.queryByRole("button", { name: "Sign in with a passkey" }),
  ).not.toBeInTheDocument();
  await user.type(code, "bad");
  await user.click(screen.getByRole("button", { name: "Create the passkey" }));
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "This code is wrong or has expired.",
  );

  await user.clear(code);
  await user.type(code, " GOOD-CODE ");
  await user.click(screen.getByRole("button", { name: "Create the passkey" }));

  expect(
    await screen.findByText("No Claude session is open on this machine."),
  ).toBeInTheDocument();
  expect(codes).toEqual(["bad", "GOOD-CODE"]);
  expect(browser.create).toHaveBeenCalledWith({ challenge: "new" });
});

it("lets a new device be added with a code when a passkey already exists", async () => {
  server.use(signedIn(false));
  const user = userEvent.setup();
  renderApp("/login");

  await user.click(
    await screen.findByRole("button", { name: "Add this device with a code" }),
  );
  expect(
    screen.getByRole("textbox", { name: "One-time code" }),
  ).toBeInTheDocument();

  await user.click(
    screen.getByRole("button", {
      name: "I already have a passkey on this device",
    }),
  );
  expect(
    screen.getByRole("button", { name: "Sign in with a passkey" }),
  ).toBeInTheDocument();
});

it("says so when the passkey is refused or the browser has none", async () => {
  server.use(
    signedIn(false),
    http.post("*/api/auth/login/begin", () =>
      HttpResponse.json({ publicKey: {} }),
    ),
  );
  browser.get.mockRejectedValueOnce(new Error("cancelled"));
  const user = userEvent.setup();
  const view = renderApp("/login");

  await user.click(
    await screen.findByRole("button", { name: "Sign in with a passkey" }),
  );
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "The passkey was not accepted.",
  );

  view.unmount();
  browser.supported.mockReturnValue(false);
  renderApp("/login");
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "This browser cannot use passkeys.",
  );
  expect(screen.queryByRole("button", { name: /passkey/ })).toBeNull();
});

it("goes back to the login when the hub answers that the login ended", async () => {
  server.use(
    http.get("*/api/machines", () => {
      server.use(signedIn(false));
      return HttpResponse.json({ error: "login required" }, { status: 401 });
    }),
  );
  renderApp("/");

  expect(
    await screen.findByRole("button", { name: "Sign in with a passkey" }),
  ).toBeInTheDocument();
  expect(
    screen.queryByRole("button", { name: "Sign out" }),
  ).not.toBeInTheDocument();
});

it("signs out from the top bar", async () => {
  hubAnswers();
  const left = vi.fn();
  server.use(
    http.post("*/api/auth/logout", () => {
      left();
      server.use(signedIn(false));
      return new HttpResponse(null, { status: 204 });
    }),
  );
  const user = userEvent.setup();
  renderApp("/");

  await user.click(await screen.findByRole("button", { name: "Sign out" }));

  expect(
    await screen.findByRole("button", { name: "Sign in with a passkey" }),
  ).toBeInTheDocument();
  expect(left).toHaveBeenCalledOnce();
});

it("says when the hub cannot be reached at all", async () => {
  let down = true;
  hubAnswers();
  server.use(
    http.get("*/api/auth/state", () =>
      down
        ? new HttpResponse(null, { status: 502 })
        : HttpResponse.json({ authenticated: true, registered: true }),
    ),
  );
  const user = userEvent.setup();
  renderApp("/");

  expect(await screen.findByRole("alert")).toHaveTextContent(
    "Cannot reach the hub.",
  );
  down = false;
  await user.click(screen.getByRole("button", { name: "Try again" }));

  expect(
    await screen.findByText("No Claude session is open on this machine."),
  ).toBeInTheDocument();
});

it("keeps the page and warns once when the hub stops answering after sign-in", async () => {
  hubAnswers();
  let hangUp = () => {};
  server.use(
    channel.addEventListener("connection", ({ client }) => {
      hangUp = () => client.close();
    }),
  );
  renderApp("/");
  await screen.findByText("No Claude session is open on this machine.");

  let refused = 0;
  server.use(
    http.get("*/api/auth/state", () => {
      refused += 1;
      return new HttpResponse(null, { status: 502 });
    }),
  );
  hangUp();

  await waitFor(() => expect(refused).toBeGreaterThan(0));
  expect(await screen.findByText("Hub unreachable")).toBeInTheDocument();
  expect(screen.getAllByRole("alert")).toHaveLength(1);
  expect(screen.getByRole("button", { name: "Sign out" })).toBeInTheDocument();
});

it("asks the hub for nothing behind the login while signed out", async () => {
  let asked = 0;
  server.use(
    signedIn(false),
    http.get("*/api/machines", () => {
      asked += 1;
      return HttpResponse.json({ error: "login required" }, { status: 401 });
    }),
  );
  renderApp("/");

  expect(
    await screen.findByRole("button", { name: "Sign in with a passkey" }),
  ).toBeInTheDocument();
  expect(asked).toBe(0);
});
