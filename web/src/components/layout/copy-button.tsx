import { Check, Copy } from "lucide-react";
import { useTranslation } from "react-i18next";
import { useCopy } from "@/hooks/use-copy";
import { cn } from "@/lib/utils";

type Props = {
  text: string;
  // The text shown is only a part: the reader is told that the copy is too.
  cut?: boolean;
  className?: string;
};

export function CopyButton({ text, cut = false, className }: Props) {
  const { t } = useTranslation();
  const { state, copy } = useCopy();
  const label = t(cut ? "copy.part" : "copy.text");
  const Icon = state === "copied" ? Check : Copy;

  return (
    <span className={cn("inline-flex items-center font-sans", className)}>
      {state && (
        <span role="status" className="text-xs">
          {t(
            state === "failed"
              ? "copy.failed"
              : cut
                ? "copy.copiedPart"
                : "copy.copied",
          )}
        </span>
      )}
      <button
        type="button"
        aria-label={label}
        title={label}
        onClick={() => copy(text)}
        className="flex size-11 cursor-pointer items-center justify-center md:size-9"
      >
        <Icon aria-hidden className="size-4" />
      </button>
    </span>
  );
}

// The panel leaves room on its right for the button (pr-12), which stays in place when the text scrolls.
export function CopyPanel({
  children,
  className,
  tone,
  ...copied
}: Props & { children: React.ReactNode; tone: "terminal" | "muted" }) {
  return (
    <div className={cn("relative min-w-0", className)}>
      {children}
      <CopyButton
        {...copied}
        className={cn(
          "absolute pl-2",
          tone === "terminal"
            ? "top-px right-px bg-terminal text-terminal-foreground"
            : "top-0 right-0 bg-muted",
        )}
      />
    </div>
  );
}
