import { beforeEach, expect, it, vi } from "vitest";
import { keptSubscription, pushBlocked, subscribe, unsubscribe } from "./push";

let standing: ReturnType<typeof subscriptionFor> | null;
const pushManager = {
  getSubscription: () => Promise.resolve(standing),
  subscribe: vi.fn(),
};

const subscriptionFor = (key: string) => ({
  options: {
    applicationServerKey: Uint8Array.from(atob(key), (c) => c.charCodeAt(0))
      .buffer,
  },
  unsubscribe: () => {
    standing = null;
    return Promise.resolve(true);
  },
});

beforeEach(() => {
  localStorage.clear();
  standing = null;
  pushManager.subscribe.mockReset();
  pushManager.subscribe.mockImplementation(() => {
    standing = subscriptionFor("AAAA");
    return Promise.resolve(standing);
  });
  vi.stubGlobal("Notification", {
    permission: "granted",
    requestPermission: () => Promise.resolve("granted"),
  });
  const registration = { pushManager };
  vi.stubGlobal("navigator", {
    serviceWorker: {
      register: () => Promise.resolve(registration),
      ready: Promise.resolve(registration),
      getRegistration: () => Promise.resolve(registration),
    },
  });
  return () => vi.unstubAllGlobals();
});

it("asks for nothing while the user wants no notifications", async () => {
  expect(await keptSubscription("AAAA")).toBeNull();

  await subscribe("AAAA");
  await unsubscribe();
  expect(await keptSubscription("AAAA")).toBeNull();
  expect(pushManager.subscribe).toHaveBeenCalledOnce();
});

it("makes a subscription the browser dropped anew", async () => {
  await subscribe("AAAA");
  standing = null;

  expect(await keptSubscription("AAAA")).toBe(standing);
  expect(standing).not.toBeNull();
});

it("tries again after it failed to replace the one of another hub", async () => {
  standing = subscriptionFor("BBBB");
  pushManager.subscribe.mockRejectedValueOnce(new Error("no push service"));
  await expect(keptSubscription("AAAA")).rejects.toThrow("no push service");
  expect(standing).toBeNull();

  expect(await keptSubscription("AAAA")).not.toBeNull();
});

it("does not try again by itself after the user's own try failed", async () => {
  pushManager.subscribe.mockRejectedValueOnce(new Error("no push service"));
  await expect(subscribe("AAAA")).rejects.toThrow("no push service");

  expect(await keptSubscription("AAAA")).toBeNull();
});

it("takes a request the browser turned down unseen for a refusal", async () => {
  vi.stubGlobal("Notification", {
    permission: "default",
    requestPermission: () => Promise.resolve("default"),
  });
  await expect(subscribe("AAAA")).rejects.toThrow("notifications refused");

  expect(pushBlocked()).toBe(true);
});
