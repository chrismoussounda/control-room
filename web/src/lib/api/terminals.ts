import {
  profilesResponseSchema,
  terminalSchema,
  terminalsResponseSchema,
  type Profiles,
  type Terminal,
  type TerminalRequest,
} from "@/lib/terminal-schema";
import { ApiError } from "./errors";
import { call, machinePath, post } from "./http";

export const terminalsApi = {
  async profiles(machine: string): Promise<Profiles> {
    const response = await call(`${machinePath(machine)}/profiles`);
    return profilesResponseSchema.parse(await response.json());
  },

  async list(machine: string): Promise<Terminal[]> {
    const response = await call(`${machinePath(machine)}/terminals`);
    return terminalsResponseSchema.parse(await response.json()).terminals;
  },

  async create(input: {
    machine: string;
    request: TerminalRequest;
  }): Promise<Terminal> {
    const response = await call(
      `${machinePath(input.machine)}/terminals`,
      post(input.request),
    );
    return terminalSchema.parse(await response.json());
  },

  async close(input: { machine: string; id: string }): Promise<void> {
    try {
      await call(
        `${machinePath(input.machine)}/terminals/${encodeURIComponent(input.id)}`,
        { method: "DELETE" },
      );
    } catch (error) {
      if (!(error instanceof ApiError) || error.status !== 404) throw error;
    }
  },
};
