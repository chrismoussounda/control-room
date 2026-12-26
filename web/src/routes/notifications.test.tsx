import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { beforeEach, expect, it, vi } from "vitest";
import { hubAnswers } from "@/test/hub";
import { renderApp } from "@/test/render-app";
import { server, signedIn } from "@/test/server";

const device = vi.hoisted(() => ({
  pushSupported: vi.fn(),
  pushBlocked: vi.fn(),
  keptSubscription: vi.fn(),
  subscribe: vi.fn(),
  unsubscribe: vi.fn(),
}));

// jsdom has neither service workers nor push.
vi.mock("@/lib/push", () => device);

vi.mock("@/lib/passkey", () => ({
  passkey: { supported: () => true, get: () => Promise.resolve({ id: "k" }) },
}));

const subscription = { endpoint: "https://push.example/1" };
let asked: string[];

beforeEach(() => {
  asked = [];
  device.pushSupported.mockReturnValue(true);
  device.pushBlocked.mockReturnValue(false);
  device.keptSubscription.mockResolvedValue(null);
  device.unsubscribe.mockResolvedValue(undefined);
  device.subscribe.mockResolvedValue(subscription);
  hubAnswers();
  server.use(
    http.get("*/api/journal", () => HttpResponse.json({ entries: [] })),
    http.get("*/api/push", () => HttpResponse.json({ publicKey: "the-key" })),
    http.put("*/api/push/subscription", async ({ request }) => {
      asked.push(`PUT ${JSON.stringify(await request.json())}`);
      return new HttpResponse(null, { status: 204 });
    }),
    http.delete("*/api/push/subscription", () => {
      asked.push("DELETE");
      return new HttpResponse(null, { status: 204 });
    }),
  );
});

const put = 'PUT {"endpoint":"https://push.example/1"}';

it("turns the notifications of the device on, then off", async () => {
  const user = userEvent.setup();
  renderApp("/machines");

  const start = await screen.findByRole("button", {
    name: "Turn notifications on",
  });
  await vi.waitFor(() => expect(start).toBeEnabled());
  await user.click(start);
  const stop = await screen.findByRole("button", {
    name: "Turn notifications off",
  });
  expect(device.subscribe).toHaveBeenCalledWith("the-key");
  expect(asked).toEqual([put]);

  await user.click(stop);
  await screen.findByRole("button", { name: "Turn notifications on" });
  expect(asked).toEqual([put, "DELETE"]);
  expect(device.unsubscribe).toHaveBeenCalledOnce();
});

it("ties a subscription the device already has to the present login", async () => {
  device.keptSubscription.mockResolvedValue(subscription);
  renderApp("/");

  await vi.waitFor(() => expect(asked).toEqual([put]));
  expect(device.keptSubscription).toHaveBeenCalledWith("the-key");
});

it("ties the subscription to the next login when one ends", async () => {
  device.keptSubscription.mockResolvedValue(subscription);
  const user = userEvent.setup();
  renderApp("/machines");
  const stop = await screen.findByRole("button", {
    name: "Turn notifications off",
  });

  server.use(
    signedIn(false),
    http.delete("*/api/push/subscription", () =>
      HttpResponse.json({ error: "login required" }, { status: 401 }),
    ),
    http.post("*/api/auth/login/begin", () =>
      HttpResponse.json({ publicKey: { challenge: "abc" } }),
    ),
    http.post("*/api/auth/login/finish", () => {
      server.use(signedIn(true));
      return new HttpResponse(null, { status: 204 });
    }),
  );
  await user.click(stop);
  await user.click(
    await screen.findByRole("button", { name: "Sign in with a passkey" }),
  );

  await vi.waitFor(() => expect(asked).toEqual([put, put]));
});

it("offers to check again when the hub did not take the subscription", async () => {
  device.keptSubscription.mockResolvedValue(subscription);
  server.use(
    http.put(
      "*/api/push/subscription",
      () => new HttpResponse(null, { status: 500 }),
      { once: true },
    ),
  );
  const user = userEvent.setup();
  renderApp("/machines");

  expect(await screen.findByRole("alert")).toHaveTextContent(
    "The notifications of this device could not be checked.",
  );
  await user.click(screen.getByRole("button", { name: "Check again" }));

  await screen.findByRole("button", { name: "Turn notifications off" });
  expect(asked).toEqual([put]);
});

it("keeps the notifications on when the browser would not stop them", async () => {
  device.keptSubscription.mockResolvedValue(subscription);
  device.unsubscribe.mockRejectedValue(new Error("still subscribed"));
  const user = userEvent.setup();
  renderApp("/machines");

  await user.click(
    await screen.findByRole("button", { name: "Turn notifications off" }),
  );
  expect(await screen.findByRole("alert")).toHaveTextContent(
    "The notifications could not be changed.",
  );
  expect(asked).toEqual([put]);
});

it("says why notifications could not be turned on", async () => {
  device.subscribe.mockRejectedValue(new Error("notifications refused"));
  device.pushBlocked.mockReturnValue(true);
  const user = userEvent.setup();
  renderApp("/machines");

  const start = await screen.findByRole("button", {
    name: "Turn notifications on",
  });
  await vi.waitFor(() => expect(start).toBeEnabled());
  await user.click(start);

  expect(await screen.findByRole("alert")).toHaveTextContent(
    "The browser has not allowed notifications for this address",
  );
});

it("says when the browser cannot receive notifications", async () => {
  device.pushSupported.mockReturnValue(false);
  renderApp("/machines");

  expect(
    await screen.findByText("This browser cannot receive notifications here."),
  ).toBeInTheDocument();
  expect(
    screen.getByRole("button", { name: "Turn notifications on" }),
  ).toBeDisabled();
});
