import {
  profilesResponseSchema,
  terminalSchema,
  terminalsResponseSchema,
  type Terminal,
  type TerminalRequest,
} from "@/lib/terminal-schema";
import { streamUrl } from "@/lib/terminal-stream";
import { ApiError } from "./errors";

const endpoint = (path: string) => new URL(path, window.location.origin);

export const terminalsApi = {
  async profiles(): Promise<string[]> {
    const response = await fetch(endpoint("/api/profiles"));
    if (!response.ok) throw new ApiError(response.status);
    return profilesResponseSchema.parse(await response.json()).profiles;
  },

  async list(): Promise<Terminal[]> {
    const response = await fetch(endpoint("/api/terminals"));
    if (!response.ok) throw new ApiError(response.status);
    return terminalsResponseSchema.parse(await response.json()).terminals;
  },

  async create(request: TerminalRequest): Promise<Terminal> {
    const response = await fetch(endpoint("/api/terminals"), {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(request),
    });
    if (!response.ok) throw new ApiError(response.status);
    return terminalSchema.parse(await response.json());
  },

  async close(id: string): Promise<void> {
    const response = await fetch(
      endpoint(`/api/terminals/${encodeURIComponent(id)}`),
      { method: "DELETE" },
    );
    if (!response.ok && response.status !== 404)
      throw new ApiError(response.status);
  },

  openStream(id: string): WebSocket {
    const socket = new WebSocket(streamUrl(id, window.location.origin));
    socket.binaryType = "arraybuffer";
    return socket;
  },
};
