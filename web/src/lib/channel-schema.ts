import { z } from "zod";
import { machineSchema } from "./machine-schema";
import { sessionSchema } from "./session-schema";
import { controlMessageSchema } from "./terminal-schema";

export const hubFrameSchema = z.discriminatedUnion("type", [
  z.object({ type: z.literal("alive") }),
  z.object({ type: z.literal("machines"), machines: z.array(machineSchema) }),
  z.object({
    type: z.literal("sessions"),
    machine: z.string(),
    sessions: z.array(sessionSchema),
  }),
  z.object({
    type: z.literal("control"),
    channel: z.number(),
    message: controlMessageSchema,
  }),
  z.object({
    type: z.literal("closed"),
    channel: z.number(),
    reason: z.enum(["exited", "retry", "gone"]),
  }),
]);

export type HubFrame = z.infer<typeof hubFrameSchema>;

export type PageControl =
  { type: "resize"; cols: number; rows: number } | { type: "claim" };
