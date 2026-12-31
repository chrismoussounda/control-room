import { jobsSchema, type Job } from "@/lib/job-schema";
import { call, machinePath, post } from "./http";

export const jobsApi = {
  async list(machine: string): Promise<Job[]> {
    const response = await call(`${machinePath(machine)}/turns`);
    return jobsSchema.parse(await response.json()).jobs;
  },

  async putFirst(input: { machine: string; id: string }): Promise<void> {
    await call(
      `${machinePath(input.machine)}/turns/${encodeURIComponent(input.id)}/first`,
      post(),
    );
  },

  async stop(input: { machine: string; id: string }): Promise<void> {
    await call(
      `${machinePath(input.machine)}/turns/${encodeURIComponent(input.id)}/stop`,
      post(),
    );
  },
};
