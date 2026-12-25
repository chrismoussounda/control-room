import { screen } from "@testing-library/react";
import { HttpResponse, http } from "msw";
import { expect, it } from "vitest";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";

it("shows the app name in the top bar", async () => {
  server.use(
    http.get("*/api/sessions", () => HttpResponse.json({ sessions: [] })),
  );

  renderApp("/");

  expect(await screen.findByRole("banner")).toHaveTextContent("Régie");
});
