import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { onAPhone } from "@/test/phone";
import { renderApp } from "@/test/render-app";
import { desk, hubAnswers, laptop } from "@/test/hub";

afterEach(() => vi.unstubAllGlobals());

it("shows the app name in the top bar", async () => {
  hubAnswers();

  renderApp("/");

  expect(await screen.findByRole("banner")).toHaveTextContent("Régie");
});

it("switches the language and the theme from the top bar", async () => {
  hubAnswers();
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

it("keeps the top bar short on a phone and puts the other controls at the foot", async () => {
  onAPhone();
  hubAnswers({ machines: [desk, laptop] });
  renderApp("/");

  const top = await screen.findByRole("banner");
  expect(
    await within(top).findByRole("combobox", { name: "Machines shown" }),
  ).toBeInTheDocument();
  expect(within(top).getByRole("link", { name: "Machines" })).toBeVisible();
  expect(within(top).queryByRole("button", { name: "Sign out" })).toBeNull();

  const foot = screen.getByRole("contentinfo");
  expect(within(foot).getByRole("button", { name: "Sign out" })).toBeVisible();
  expect(
    within(foot).getByRole("button", { name: "Change the theme" }),
  ).toBeVisible();
  expect(within(foot).queryByRole("link", { name: "Machines" })).toBeNull();
});

it("has every control in the top bar on a wide screen", async () => {
  hubAnswers();
  renderApp("/");

  const top = await screen.findByRole("banner");
  expect(
    await within(top).findByRole("button", { name: "Sign out" }),
  ).toBeInTheDocument();
  expect(screen.queryByRole("contentinfo")).toBeNull();
});
