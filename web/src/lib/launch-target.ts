export const shellTarget = "shell";

export type LaunchTarget = { machine: string; target: string };

// Profiles of the same name exist on several machines: an option needs both to be told apart.
export function targetKey({ machine, target }: LaunchTarget): string {
  return `${encodeURIComponent(machine)}/${target}`;
}

export function targetOf(key: string): LaunchTarget {
  const cut = key.indexOf("/");
  return {
    machine: decodeURIComponent(key.slice(0, cut)),
    target: key.slice(cut + 1),
  };
}

export function requestFor(target: string, cwd: string) {
  const folder = cwd.trim();
  return target === shellTarget
    ? ({ kind: "shell", cwd: folder } as const)
    : ({ kind: "claude", profile: target, cwd: folder } as const);
}
