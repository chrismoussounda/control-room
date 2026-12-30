import { z } from "zod";

export const browserSpaceSchema = z.object({
  id: z.string(),
  project: z.string(),
  name: z.string(),
  kept: z.boolean(),
  yours: z.boolean(),
  url: z.string(),
  // Not told by an older shared browser.
  width: z.number().optional(),
  height: z.number().optional(),
});

export const browserResponseSchema = z.object({
  spaces: z.array(browserSpaceSchema),
});

export const browserPictureSchema = z.object({
  at: z.number(),
  jpeg: z.string(),
});

export type BrowserSpace = z.infer<typeof browserSpaceSchema>;

export type BrowserPicture = z.infer<typeof browserPictureSchema>;

export type BrowserKey = "Enter" | "Backspace" | "Tab" | "Escape";

export type BrowserAction =
  | { do: "take" | "give" | "back" | "window" }
  | { do: "click"; x: number; y: number }
  | { do: "wheel"; x: number; y: number; value: number }
  | { do: "text" | "open"; value: string }
  | { do: "key"; value: string }
  | { do: "size"; width: number; height: number };
