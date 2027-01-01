import {
  Link,
  useCanGoBack,
  useRouter,
  type LinkProps,
} from "@tanstack/react-router";
import { ArrowLeft } from "lucide-react";
import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

export function PageHead({
  title,
  back,
  parent = "/",
  note,
  oneLine = false,
  sticky = true,
  children,
}: {
  title: ReactNode;
  back: string;
  parent?: LinkProps["to"];
  note?: ReactNode;
  oneLine?: boolean;
  sticky?: boolean;
  children?: ReactNode;
}) {
  const router = useRouter();
  const canGoBack = useCanGoBack();

  return (
    <div
      className={cn(
        "-mx-4 flex flex-wrap items-center gap-x-3 border-b border-rule bg-background pr-4 pl-1 md:-mx-7 md:pr-7 md:pl-4",
        sticky && "sticky top-0 z-10",
      )}
    >
      <Link
        to={parent}
        aria-label={back}
        title={back}
        className="-mr-3 flex size-11 shrink-0 items-center justify-center self-start text-muted-foreground hover:text-foreground"
        onClick={(event) => {
          const opensElsewhere =
            event.ctrlKey || event.metaKey || event.shiftKey;
          if (!canGoBack || opensElsewhere) return;
          event.preventDefault();
          router.history.back();
        }}
      >
        <ArrowLeft aria-hidden className="size-5" />
      </Link>
      <div className="min-w-0 flex-1 py-2">
        <h1
          className={cn(
            "font-heading text-lg leading-7 font-semibold",
            oneLine ? "truncate" : "break-words",
          )}
        >
          {title}
        </h1>
        {note}
      </div>
      {children}
    </div>
  );
}
