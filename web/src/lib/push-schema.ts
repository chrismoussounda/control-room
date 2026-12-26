import { z } from "zod";

export const pushKeySchema = z.object({ publicKey: z.string() });
