import { useQuery } from "@tanstack/react-query";
import { appApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";
import { useChannelStore } from "@/stores/channel";

// An installed app stays loaded for days. A new version restarts the hub, which cuts the link: its
// return is the time to look.
export function useNewVersion(): boolean {
  const linked = useChannelStore((state) => state.link === "open");
  const outdated = useQuery({
    queryKey: queryKeys.outdated,
    queryFn: appApi.outdated,
    enabled: linked,
    staleTime: 0,
  });
  return outdated.data === true;
}
