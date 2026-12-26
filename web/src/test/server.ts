import { ws } from "msw";
import { setupServer } from "msw/node";

export const sessionsStream = ws.link("ws://*/api/sessions/stream");

export const server = setupServer(
  sessionsStream.addEventListener("connection", () => {}),
);
