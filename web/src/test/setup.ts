import { useDraftStore } from "@/stores/drafts";
import { useSentStore } from "@/stores/sent-messages";
import "@testing-library/jest-dom/vitest";
import { cleanup, configure } from "@testing-library/react";
import { afterAll, afterEach, beforeAll } from "vitest";
import i18n from "@/i18n";
import { useMachineStore } from "@/stores/machine";
import { server } from "./server";

configure({ asyncUtilTimeout: 3000 });

// jsdom lays nothing out, so nothing ever changes size.
Object.defineProperty(document, "fonts", { value: new EventTarget() });
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

beforeAll(async () => {
  server.listen({ onUnhandledFrame: "error" });
  await i18n.changeLanguage("en");
});

afterEach(() => {
  cleanup();
  useMachineStore.setState({ selected: null });
  localStorage.clear();
  sessionStorage.clear();
  useDraftStore.setState({ drafts: {} });
  useSentStore.setState({ sent: {} });
  server.resetHandlers();
});

afterAll(() => server.close());
