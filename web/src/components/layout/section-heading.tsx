import { cn } from "@/lib/utils";

export function SectionHeading({
  id,
  title,
  count,
  accent = false,
}: {
  id: string;
  title: string;
  count?: number;
  accent?: boolean;
}) {
  return (
    <div
      className={cn(
        "flex items-baseline gap-2 border-b pt-6 pb-2",
        accent ? "border-primary text-primary" : "border-rule",
      )}
    >
      <h2 id={id} className="font-heading text-base font-semibold italic">
        {title}
      </h2>
      {count !== undefined && (
        <span className="font-mono text-xs text-muted-foreground">{count}</span>
      )}
    </div>
  );
}
