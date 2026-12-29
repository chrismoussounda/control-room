import {
  browserPictureSchema,
  browserResponseSchema,
  type BrowserAction,
  type BrowserPicture,
  type BrowserSpace,
} from "@/lib/browser-schema";
import { ApiError } from "./errors";
import { call, machinePath, post } from "./http";

const spacePath = (machine: string, space: string) =>
  `${machinePath(machine)}/browser/${encodeURIComponent(space)}`;

export const browserApi = {
  async spaces(machine: string): Promise<BrowserSpace[]> {
    try {
      const response = await call(`${machinePath(machine)}/browser`);
      return browserResponseSchema.parse(await response.json()).spaces;
    } catch (error) {
      // An older agent does not know the shared browser.
      if (error instanceof ApiError && error.status === 404) return [];
      throw error;
    }
  },

  // Waits for a picture newer than the last one shown; none after some seconds without a change.
  async picture(
    machine: string,
    space: string,
    after: number,
    signal: AbortSignal,
  ): Promise<BrowserPicture | undefined> {
    const response = await call(
      `${spacePath(machine, space)}/picture?after=${after}`,
      { signal },
    );
    if (response.status === 204) return undefined;
    return browserPictureSchema.parse(await response.json());
  },

  async act(
    machine: string,
    space: string,
    action: BrowserAction,
  ): Promise<void> {
    await call(`${spacePath(machine, space)}/actions`, post(action));
  },
};
