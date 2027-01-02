import type { SessionGroup } from "@/lib/session-order";
import { cn } from "@/lib/utils";

const marks: Record<SessionGroup, string> = {
  waiting: "bg-primary",
  active: "rounded-full bg-running",
  idle: "border border-muted-foreground",
};

export function SessionMark({
  group,
  className,
}: {
  group: SessionGroup;
  className?: string;
}) {
  return (
    <span
      aria-hidden
      className={cn("size-2 shrink-0", marks[group], className)}
    />
  );
}
