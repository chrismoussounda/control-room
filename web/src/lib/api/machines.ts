import {
  machinesResponseSchema,
  oneTimeCodeSchema,
  type Machine,
  type OneTimeCode,
} from "@/lib/machine-schema";
import { call, machinePath, post } from "./http";

export const machinesApi = {
  async list(): Promise<Machine[]> {
    const response = await call("/api/machines");
    return machinesResponseSchema.parse(await response.json()).machines;
  },

  async enrolCode(): Promise<OneTimeCode> {
    const response = await call("/api/machines/codes", post());
    return oneTimeCodeSchema.parse(await response.json());
  },

  async revoke(machine: string): Promise<void> {
    await call(machinePath(machine), { method: "DELETE" });
  },
};
