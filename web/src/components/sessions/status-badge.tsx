import type { ReactNode } from "react";
import { Badge } from "@/components/ui/badge";

const variants = {
  waiting: "destructive",
  busy: "default",
  shell: "default",
  idle: "secondary",
} as const;

export function StatusBadge({
  status,
  children,
}: {
  status: string;
  children: ReactNode;
}) {
  const variant =
    status in variants ? variants[status as keyof typeof variants] : "outline";
  return (
    <Badge variant={variant} className="h-7 shrink-0 px-3 text-sm">
      {children}
    </Badge>
  );
}
