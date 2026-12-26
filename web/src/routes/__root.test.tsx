import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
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

it("switches the language and the theme from the top bar", async () => {
  server.use(
    http.get("*/api/sessions", () => HttpResponse.json({ sessions: [] })),
  );
  const user = userEvent.setup();
  renderApp("/");

  await user.click(
    await screen.findByRole("button", { name: "Switch to French" }),
  );
  expect(
    await screen.findByRole("button", { name: "Passer en anglais" }),
  ).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Passer en anglais" }));

  const theme = await screen.findByRole("button", { name: "Change the theme" });
  expect(theme).toHaveTextContent("Auto");
  await user.click(theme);
  await user.click(theme);
  expect(theme).toHaveTextContent("Dark");
  expect(document.documentElement).toHaveClass("dark");
  await user.click(theme);
  expect(document.documentElement).not.toHaveClass("dark");
});
