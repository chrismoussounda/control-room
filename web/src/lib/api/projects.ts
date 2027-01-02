import {
  handoffSchema,
  pastConversationsSchema,
  projectsResponseSchema,
  pullsResponseSchema,
  type Handoff,
  type PastConversation,
  type Project,
  type Pull,
} from "@/lib/project-schema";
import { terminalSchema, type Terminal } from "@/lib/terminal-schema";
import { ApiError } from "./errors";
import { call, machinePath, post } from "./http";

const conversationsPath = (machine: string, project: string) =>
  `${machinePath(machine)}/projects/${encodeURIComponent(project)}/conversations`;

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

  async conversations(
    machine: string,
    project: string,
  ): Promise<PastConversation[]> {
    try {
      const response = await call(conversationsPath(machine, project));
      return pastConversationsSchema.parse(await response.json()).conversations;
    } catch (error) {
      // An older agent does not know them.
      if (error instanceof ApiError && error.status === 404) return [];
      throw error;
    }
  },

  async resume(input: {
    machine: string;
    project: string;
    session: string;
    profile: string;
    handOver: boolean;
  }): Promise<Terminal> {
    const response = await call(
      `${conversationsPath(input.machine, input.project)}/${encodeURIComponent(input.session)}/resume`,
      post({ profile: input.profile, handOver: input.handOver }),
    );
    return terminalSchema.parse(await response.json());
  },
};
