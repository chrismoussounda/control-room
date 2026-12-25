import { screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { renderApp } from "@/test/render-app";

it("shows the app name in the top bar", async () => {
  renderApp("/");

  expect(await screen.findByRole("banner")).toHaveTextContent("Régie");
});
