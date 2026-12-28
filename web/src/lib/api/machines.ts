import { loadSchema, type MachineLoad } from "@/lib/load-schema";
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

  async load(machine: string): Promise<MachineLoad> {
    const response = await call(`${machinePath(machine)}/load`);
    return loadSchema.parse(await response.json());
  },

  async enrolCode(): Promise<OneTimeCode> {
    const response = await call("/api/machines/codes", post());
    return oneTimeCodeSchema.parse(await response.json());
  },

  async revoke(machine: string): Promise<void> {
    await call(machinePath(machine), { method: "DELETE" });
  },
};
