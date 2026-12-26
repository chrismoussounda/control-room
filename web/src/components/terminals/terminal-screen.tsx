import { Link } from "@tanstack/react-router";
import { useTranslation } from "react-i18next";
import { useTerminalStream } from "@/hooks/use-terminal-stream";
import { useTerminals } from "@/hooks/use-terminals";

export function TerminalScreen({ id }: { id: string }) {
  const { t } = useTranslation();
  const terminals = useTerminals();
  const { containerRef, state, exitCode } = useTerminalStream(id);
  const terminal = terminals.data?.find((candidate) => candidate.id === id);
  const missing = terminals.isSuccess && !terminal;

  return (
    <section className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-3">
        <Link to="/" className="py-2 text-base underline underline-offset-4">
          {t("terminals.back")}
        </Link>
        <h1 className="font-heading text-xl font-semibold">
          {terminal?.title ?? t("terminals.one")}
        </h1>
        <p role="status" className="ml-auto text-sm text-muted-foreground">
          {missing
            ? t("terminals.missing")
            : state === "exited"
              ? t("terminals.exited", { code: exitCode ?? 0 })
              : t(`terminals.state.${state}`)}
        </p>
      </div>
      <div className="h-[calc(100svh-13rem)] rounded-lg bg-black p-2 md:h-[calc(100svh-11rem)]">
        <div
          ref={containerRef}
          aria-label={t("terminals.one")}
          className="size-full overflow-hidden"
        />
      </div>
    </section>
  );
}
