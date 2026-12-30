import type { SharedWorkNote } from "@/hooks/use-shared-work";
import { cn } from "@/lib/utils";

export function SharedWork({
  notes,
  className,
}: {
  notes: SharedWorkNote[];
  className?: string;
}) {
  return notes.map(({ kind, text, clash }) => (
    <p
      key={kind}
      className={cn(
        "text-sm break-words",
        clash ? "font-semibold text-primary" : "text-muted-foreground",
        className,
      )}
    >
      {text}
    </p>
  ));
}
