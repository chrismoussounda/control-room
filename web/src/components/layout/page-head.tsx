import { ArrowLeft } from "lucide-react";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { useBack } from "@/hooks/use-back";
import { usePane } from "@/hooks/use-pane";
import { cn } from "@/lib/utils";

export function PageHead({
  title,
  note,
  oneLine = false,
  sticky = true,
  children,
}: {
  title: ReactNode;
  note?: ReactNode;
  oneLine?: boolean;
  sticky?: boolean;
  children?: ReactNode;
}) {
  const { t } = useTranslation();
  const back = useBack();
  const inPane = usePane() !== undefined;

  return (
    <div
      data-back={back ? "" : undefined}
      className={cn(
        "group/head -mx-4 flex flex-wrap items-center gap-x-3 border-b border-rule bg-background pr-4 @3xl/page:-mx-7 @3xl/page:pr-7",
        back ? "pl-1 @3xl/page:pl-4" : "pl-4 @3xl/page:pl-7",
        sticky && "sticky top-0 z-10",
      )}
    >
      {back && (
        <button
          type="button"
          aria-label={t("app.back")}
          title={t("app.back")}
          className="-mr-3 flex size-11 shrink-0 items-center justify-center self-start text-muted-foreground hover:text-foreground"
          onClick={back}
        >
          <ArrowLeft aria-hidden className="size-5" />
        </button>
      )}
      <div
        className={cn(
          "min-w-0 flex-1 py-2",
          inPane && "flex items-baseline gap-x-3",
        )}
      >
        <h1
          className={cn(
            "font-heading leading-7 font-semibold",
            inPane ? "min-w-0 text-base" : "text-lg",
            oneLine ? "truncate" : "break-words",
          )}
        >
          {title}
        </h1>
        {inPane ? <div className="max-w-1/2 shrink-0">{note}</div> : note}
      </div>
      {children}
    </div>
  );
}
