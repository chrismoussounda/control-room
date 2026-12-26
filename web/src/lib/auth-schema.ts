import { z } from "zod";

export const authStateSchema = z.object({
  authenticated: z.boolean(),
  registered: z.boolean(),
});

export const passkeyOptionsSchema = z.object({
  publicKey: z.record(z.string(), z.unknown()),
});

export type AuthState = z.infer<typeof authStateSchema>;
