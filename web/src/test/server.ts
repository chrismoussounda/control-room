import { HttpResponse, http, ws } from "msw";
import { setupServer } from "msw/node";

export const channel = ws.link("ws://*/api/channel");

export function signedIn(authenticated: boolean, registered = true) {
  return http.get("*/api/auth/state", () =>
    HttpResponse.json({ authenticated, registered }),
  );
}

export const server = setupServer(
  signedIn(true),
  channel.addEventListener("connection", () => {}),
);
