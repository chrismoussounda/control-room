import { useDurationLabel } from "@/hooks/use-duration-label";
import { useNow } from "@/hooks/use-now";

export function Elapsed({ since }: { since: Date }) {
  const durationLabel = useDurationLabel();
  const now = useNow(1000);
  return (
    <span className="shrink-0 tabular-nums">
      {durationLabel(now.getTime() - since.getTime())}
    </span>
  );
}
