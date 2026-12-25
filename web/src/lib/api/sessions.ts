import { sessionsResponseSchema, type Session } from "@/lib/session-schema";
import { ApiError } from "./errors";

export const sessionsApi = {
  async list(): Promise<Session[]> {
    const response = await fetch(
      new URL("/api/sessions", window.location.origin),
    );
    if (!response.ok) throw new ApiError(response.status);
    return sessionsResponseSchema.parse(await response.json()).sessions;
  },

  openStream(): WebSocket {
    const url = new URL("/api/sessions/stream", window.location.origin);
    url.protocol = url.protocol === "https:" ? "wss:" : "ws:";
    return new WebSocket(url);
  },

  readFrame(frame: string): Session[] | undefined {
    try {
      const parsed = sessionsResponseSchema.safeParse(JSON.parse(frame));
      return parsed.success ? parsed.data.sessions : undefined;
    } catch {
      return undefined;
    }
  },
};
