export const queryKeys = {
  auth: ["auth"] as const,
  machines: ["machines"] as const,
  terminals: (machine: string) => ["terminals", machine] as const,
  profiles: (machine: string) => ["profiles", machine] as const,
};
