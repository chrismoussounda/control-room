import { useChannelStore } from "@/stores/channel";

export function useHubStatus(): "connected" | "disconnected" | "unknown" {
  const link = useChannelStore((state) => state.link);
  if (link === "closed") return "disconnected";
  return link === "open" ? "connected" : "unknown";
}
