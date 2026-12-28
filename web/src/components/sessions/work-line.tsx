import { useTranslation } from "react-i18next";
import { useWorkWord } from "@/hooks/use-work-word";
import { compactCount } from "@/lib/format";
import { toolView } from "@/lib/tool-view";
import type { Work } from "@/lib/turn";
import { Elapsed } from "./elapsed";

export function WorkLine({ work, folder }: { work: Work; folder: string }) {
  const { t, i18n } = useTranslation();
  const word = useWorkWord(work.since);
  const view = work.call && toolView(work.call, undefined, folder);
  return (
    <div
      role="group"
      aria-label={t("conversation.work.title")}
      className="mb-4 flex min-w-0 items-baseline gap-x-2 text-sm"
    >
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
        <Elapsed since={work.since} />
        {work.tokens > 0 && (
          <span className="tabular-nums">
            · ↓{" "}
            {t("conversation.work.tokens", {
              tokens: compactCount(work.tokens, i18n.language),
            })}
          </span>
        )}
      </span>
    </div>
  );
}
