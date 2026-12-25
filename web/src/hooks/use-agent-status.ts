import { useSessions } from "./use-sessions";

export function useAgentStatus(): "connected" | "disconnected" | "unknown" {
  const sessions = useSessions();
  if (sessions.isError) return "disconnected";
  return sessions.isSuccess ? "connected" : "unknown";
}
