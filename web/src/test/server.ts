import { ws } from "msw";
import { setupServer } from "msw/node";

export const channel = ws.link("ws://*/api/channel");

export const server = setupServer(
  channel.addEventListener("connection", () => {}),
);
