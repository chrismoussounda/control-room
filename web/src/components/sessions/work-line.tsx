import { useTranslation } from "react-i18next";
import { useBackground } from "@/hooks/use-background";
import { useWorkWord } from "@/hooks/use-work-word";
import { compactCount } from "@/lib/format";
import type { Session } from "@/lib/session-schema";
import { toolView } from "@/lib/tool-view";
import type { Work } from "@/lib/turn";
import { Elapsed } from "./elapsed";

export function WorkLine({
  work,
  machineId,
  session,
}: {
  work: Work;
  machineId: string;
  session: Session | undefined;
}) {
  const { t, i18n } = useTranslation();
  const word = useWorkWord(work.since);
  const background = useBackground(machineId, session, work.call);
  const view = work.call && toolView(work.call, undefined, session?.cwd ?? "");
  const tokens = work.tokens > 0 && (
    <span className="tabular-nums">
      · ↓{" "}
      {t("conversation.work.tokens", {
        tokens: compactCount(work.tokens, i18n.language),
      })}
    </span>
  );
  return (
    <div
      role="group"
      aria-label={t("conversation.work.title")}
      className="mb-4 text-sm"
    >
      <div className="flex min-w-0 items-baseline gap-x-2">
        <span
          aria-hidden
          className="w-4 shrink-0 work-mark text-center text-base leading-none text-primary"
        />
        <span className="min-w-0 truncate font-semibold text-primary">
          {work.shell
            ? t("conversation.work.shell")
            : view
              ? `${view.name} · ${view.target}`
              : word}
        </span>
        <span className="flex shrink-0 gap-x-1 text-muted-foreground">
          <Elapsed since={work.call?.at ?? work.since} />
          {!view && tokens}
        </span>
      </div>
      {view && (
        <div className="flex flex-wrap items-center justify-between gap-x-3 pl-6 text-muted-foreground">
          <span className="flex min-h-11 items-center gap-x-1">
            {t("conversation.work.turn")} <Elapsed since={work.since} />
            {tokens}
          </span>
          {background.offered && (
            <button
              type="button"
              className="min-h-11 text-foreground underline underline-offset-4 disabled:opacity-50"
              disabled={background.isSending}
              onClick={background.press}
            >
              {t(
                background.isSending
                  ? "conversation.work.leaving"
                  : "conversation.work.background",
              )}
            </button>
          )}
          {background.failed && (
            <p role="alert" className="basis-full text-destructive">
              {t("conversation.work.backgroundFailed")}
            </p>
          )}
        </div>
      )}
    </div>
  );
}
