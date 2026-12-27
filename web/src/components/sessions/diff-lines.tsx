import { useTranslation } from "react-i18next";
import type { DiffLine } from "@/lib/tool-view";
import { cn } from "@/lib/utils";

const marks = { added: "+", removed: "-", same: " ", gap: " " };

export function DiffLines({ lines }: { lines: DiffLine[] }) {
  const { t } = useTranslation();
  return lines.map(({ change, number, text }, index) => (
    <span
      key={index}
      className={cn(
        "relative flex",
        change === "added" && "bg-running/15",
        change === "removed" && "bg-destructive/15",
        change === "gap" && "text-muted-foreground",
      )}
    >
      {number !== undefined && (
        <span
          aria-hidden
          className="w-10 shrink-0 pr-2 text-right text-muted-foreground select-none"
        >
          {number}
        </span>
      )}
      <span aria-hidden className="w-4 shrink-0 text-center select-none">
        {marks[change]}
      </span>
      {(change === "added" || change === "removed") && (
        <span className="sr-only">{t(`conversation.${change}`)} </span>
      )}
      <span className="min-w-0 flex-1 break-words whitespace-pre-wrap">
        {text || " "}
      </span>
    </span>
  ));
}
