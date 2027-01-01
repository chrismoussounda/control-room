import { Link, type LinkProps } from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import type { ReactNode } from "react";

export function PageHead({
  id,
  to,
  back,
  children,
  count,
}: {
  id?: string;
  to: LinkProps["to"];
  back: string;
  children?: ReactNode;
  count?: number;
}) {
  return (
    <div className="sticky top-0 z-10 -mx-4 flex items-start gap-1 border-b border-rule bg-background px-2 py-1 md:-mx-7 md:px-5">
      <Link
        to={to}
        aria-label={back}
        title={back}
        className="flex size-11 shrink-0 items-center justify-center text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft aria-hidden className="size-5" />
      </Link>
      <h1
        id={id}
        className="min-w-0 py-2 font-heading text-xl font-semibold break-words"
      >
        {children}
      </h1>
      {count !== undefined && (
        <span className="py-3.5 pl-1 font-mono text-xs text-muted-foreground">
          {count}
        </span>
      )}
    </div>
  );
}
