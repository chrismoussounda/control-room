const separator = ".";

export type SubagentPlace = { session: string; subagent: string };

// One address holds both: a subagent is only known within its session.
export const subagentAddress = ({ session, subagent }: SubagentPlace) =>
  `${session}${separator}${subagent}`;

export function subagentPlace(address: string): SubagentPlace {
  const at = address.indexOf(separator);
  return at < 0
    ? { session: address, subagent: "" }
    : { session: address.slice(0, at), subagent: address.slice(at + 1) };
}
