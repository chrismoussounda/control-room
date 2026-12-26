import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { useConfirmClose } from "@/hooks/use-confirm-close";
import { useTerminalStream } from "@/hooks/use-terminal-stream";
import { useTerminals } from "@/hooks/use-terminals";
import { cn } from "@/lib/utils";

const control = "min-h-11 text-sm underline underline-offset-4";

export function TerminalScreen({ id }: { id: string }) {
  const { t } = useTranslation();
  const terminals = useTerminals();
  const { containerRef, state, exitCode } = useTerminalStream(id);
  const closing = useConfirmClose(id);
  const terminal = terminals.data?.find((candidate) => candidate.id === id);
  const missing = terminals.isSuccess && !terminal;

  return (
    <section className="flex flex-1 flex-col">
      <div className="flex flex-wrap items-baseline gap-x-4 border-b border-rule">
        <Link to="/" className={cn(control, "py-3 text-muted-foreground")}>
          {t("terminals.back")}
        </Link>
        <h1 className="min-w-0 font-heading text-lg font-semibold break-words">
          {terminal?.title ?? t("terminals.one")}
        </h1>
        <p role="status" className="ml-auto text-sm text-muted-foreground">
          {missing
            ? t("terminals.missing")
            : state === "exited"
              ? t("terminals.exited", { code: exitCode ?? 0 })
              : t(`terminals.state.${state}`)}
        </p>
        {terminal && (
          <button
            type="button"
            className={cn(
              control,
              closing.armed
                ? "font-semibold text-destructive"
                : "text-muted-foreground",
            )}
            disabled={closing.isPending}
            onClick={closing.press}
          >
            {closing.armed ? t("terminals.confirmClose") : t("terminals.close")}
          </button>
        )}
      </div>
      <div className="relative -mx-4 min-h-64 flex-1 bg-terminal md:mx-0 md:my-3">
        <div
          ref={containerRef}
          aria-label={t("terminals.one")}
          className="absolute inset-2 overflow-hidden"
        />
      </div>
    </section>
  );
}
