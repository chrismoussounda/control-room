export const queryKeys = {
  machines: ["machines"] as const,
  terminals: (machine: string) => ["terminals", machine] as const,
  profiles: (machine: string) => ["profiles", machine] as const,
};
