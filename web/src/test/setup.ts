import "@testing-library/jest-dom/vitest";
import { cleanup, configure } from "@testing-library/react";
import { afterAll, afterEach, beforeAll } from "vitest";
import i18n from "@/i18n";
import { server } from "./server";

configure({ asyncUtilTimeout: 3000 });

beforeAll(async () => {
  server.listen({ onUnhandledFrame: "error" });
  await i18n.changeLanguage("en");
});

afterEach(() => {
  cleanup();
  server.resetHandlers();
});

afterAll(() => server.close());
