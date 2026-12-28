import {
  absenceSchema,
  busySchema,
  type AbsenceEntry,
  type Busy,
} from "@/lib/busy-schema";
import { call, machinePath, put } from "./http";

export const busyApi = {
  async get(machine: string): Promise<Busy> {
    const response = await call(`${machinePath(machine)}/busy`);
    return busySchema.parse(await response.json());
  },

  async absence(machine: string): Promise<AbsenceEntry[]> {
    const response = await call(`${machinePath(machine)}/absence`);
    return absenceSchema.parse(await response.json()).entries;
  },

  async set(machine: string, busy: boolean): Promise<Busy> {
    const response = await call(`${machinePath(machine)}/busy`, put({ busy }));
    return busySchema.parse(await response.json());
  },
};
