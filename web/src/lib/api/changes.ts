import {
  changedPlacesSchema,
  changesDiffSchema,
  type ChangedPlaces,
  type ChangesDiff,
} from "@/lib/change-schema";
import type { FilePlace } from "./files";
import { call, machinePath } from "./http";

const path = (machine: string, project: string) =>
  `${machinePath(machine)}/projects/${encodeURIComponent(project)}/changes`;

export const changesApi = {
  async list(machine: string, project: string): Promise<ChangedPlaces> {
    const response = await call(path(machine, project));
    return changedPlacesSchema.parse(await response.json());
  },

  async diff({ machine, project, at }: FilePlace): Promise<ChangesDiff> {
    const response = await call(
      `${path(machine, project)}/diff?${new URLSearchParams({ at })}`,
    );
    return changesDiffSchema.parse(await response.json());
  },
};
