import {
  handoffSchema,
  projectsResponseSchema,
  pullsResponseSchema,
  type Handoff,
  type Project,
  type Pull,
} from "@/lib/project-schema";
import { ApiError } from "./errors";
import { call, machinePath } from "./http";

export const projectsApi = {
  async list(machine: string): Promise<Project[]> {
    try {
      const response = await call(`${machinePath(machine)}/projects`);
      return projectsResponseSchema.parse(await response.json()).projects;
    } catch (error) {
      // An older agent does not know the projects.
      if (error instanceof ApiError && error.status === 404) return [];
      throw error;
    }
  },

  async pulls(machine: string): Promise<Pull[]> {
    const response = await call(`${machinePath(machine)}/pulls`);
    return pullsResponseSchema.parse(await response.json()).pulls;
  },

  async handoff(machine: string, project: string): Promise<Handoff> {
    const response = await call(
      `${machinePath(machine)}/projects/${encodeURIComponent(project)}/handoff`,
    );
    return handoffSchema.parse(await response.json());
  },
};
