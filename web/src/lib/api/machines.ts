import { machinesResponseSchema, type Machine } from "@/lib/machine-schema";
import { call } from "./http";

export const machinesApi = {
  async list(): Promise<Machine[]> {
    const response = await call("/api/machines");
    return machinesResponseSchema.parse(await response.json()).machines;
  },
};
