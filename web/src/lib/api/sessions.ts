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
};
