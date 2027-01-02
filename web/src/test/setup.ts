import { emptyDesk } from "@/lib/desk-model";
import { useDeskStore } from "@/stores/desk";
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

// jsdom does not scroll.
Element.prototype.scrollIntoView = () => {};

// jsdom's window is 1024 px wide, where the desk begins: a test asks for it with onADesk().
window.matchMedia = (media) =>
  Object.assign(new EventTarget(), {
    media,
    matches: false,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
  });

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
  useDeskStore.setState(emptyDesk);
  server.resetHandlers();
});

afterAll(() => server.close());
