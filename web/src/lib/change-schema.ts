import { z } from "zod";

const changedPlaceSchema = z.object({
  folder: z.string(),
  branch: z.string().default(""),
  files: z.number(),
  unread: z.boolean().default(false),
});

export const changedPlacesSchema = z.object({
  places: z.array(changedPlaceSchema),
  checkouts: z.number(),
});

export const changesDiffSchema = z.object({
  text: z.string(),
  cut: z.boolean().default(false),
  hidden: z.number().default(0),
});

export type ChangedPlaces = z.infer<typeof changedPlacesSchema>;
export type ChangedPlace = z.infer<typeof changedPlaceSchema>;
export type ChangesDiff = z.infer<typeof changesDiffSchema>;
