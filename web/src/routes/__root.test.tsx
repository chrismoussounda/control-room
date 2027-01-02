import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HttpResponse, http } from "msw";
import { afterEach, expect, it, vi } from "vitest";
import { onAPhone } from "@/test/phone";
import { renderApp } from "@/test/render-app";
import { server } from "@/test/server";
import { desk, hubAnswers, laptop } from "@/test/hub";

afterEach(() => vi.unstubAllGlobals());

it("shows the app name in the top bar", async () => {
  hubAnswers();

  renderApp("/");

  expect(await screen.findByRole("banner")).toHaveTextContent("Régie");
});

it("leads home from an address that has no page", async () => {
  hubAnswers();

  renderApp("/nowhere");

  expect(
    await screen.findByRole("heading", { name: "This page does not exist." }),
  ).toBeVisible();
  expect(
    screen.getByRole("link", { name: "Go to the home page" }),
  ).toHaveAttribute("href", "/");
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

function hubServes(script: string) {
  const loaded = document.createElement("script");
  loaded.type = "module";
  loaded.setAttribute("src", "/assets/index-old.js");
  document.head.append(loaded);
  let asked = 0;
  server.use(
    http.get(new URL("/", window.location.origin).href, () => {
      asked += 1;
      return HttpResponse.html(
        `<script type="module" src="${script}"></script>`,
      );
    }),
  );
  return { asked: () => asked, remove: () => loaded.remove() };
}

it("offers to reload when the hub serves another version", async () => {
  hubAnswers();
  const page = hubServes("/assets/index-new.js");
  renderApp("/");

  expect(await screen.findByRole("button", { name: "Reload" })).toBeVisible();
  page.remove();
});

it("says nothing while the page is the version the hub serves", async () => {
  hubAnswers();
  const page = hubServes("/assets/index-old.js");
  renderApp("/");

  await waitFor(() => expect(page.asked()).toBeGreaterThan(0));
  expect(screen.queryByRole("button", { name: "Reload" })).toBeNull();
  page.remove();
});
