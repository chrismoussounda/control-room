import { z } from "zod";

const optionalDate = z
  .string()
  .nullable()
  .transform((value) => (value ? new Date(value) : null));

export const machineSchema = z.object({
  id: z.string(),
  name: z.string(),
  online: z.boolean(),
  createdAt: z.coerce.date(),
  lastSeenAt: optionalDate,
});

export const machinesResponseSchema = z.object({
  machines: z.array(machineSchema),
});

export type Machine = z.infer<typeof machineSchema>;

export const oneTimeCodeSchema = z.object({
  code: z.string(),
  expiresAt: z.coerce.date(),
});

export type OneTimeCode = z.infer<typeof oneTimeCodeSchema>;
