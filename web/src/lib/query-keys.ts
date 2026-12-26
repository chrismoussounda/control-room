export const queryKeys = {
  auth: ["auth"] as const,
  journal: ["journal"] as const,
  machines: ["machines"] as const,
  push: ["push"] as const,
  terminals: (machine: string) => ["terminals", machine] as const,
  profiles: (machine: string) => ["profiles", machine] as const,
};
