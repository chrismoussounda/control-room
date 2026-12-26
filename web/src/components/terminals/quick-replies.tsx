import { CornerDownLeft } from "lucide-react";
import { useTranslation } from "react-i18next";
import { useQuickReplies } from "@/hooks/use-quick-replies";
import type { TerminalKey } from "@/lib/terminal-keys";
import { touchBar, touchKey } from "./touch-bar";

const choices = ["1", "2", "3"] as const;

export function QuickReplies({
  press,
  disabled,
}: {
  press: (key: TerminalKey) => void;
  disabled: boolean;
}) {
  const { t } = useTranslation();
  const { choose, held } = useQuickReplies(press);

  return (
    <div
      role="toolbar"
      aria-label={t("terminals.replies.title")}
      className={`${touchBar} grid-cols-4`}
      onMouseDown={(event) => event.preventDefault()}
    >
      {choices.map((choice) => (
        <button
          key={choice}
          type="button"
          className={`${touchKey} font-semibold`}
          aria-label={t("terminals.replies.choice", { choice })}
          disabled={disabled || held}
          onClick={() => choose(choice)}
        >
          {choice}
        </button>
      ))}
      <button
        type="button"
        className={touchKey}
        aria-label={t("terminals.replies.enter")}
        disabled={disabled || held}
        onClick={() => choose("enter")}
      >
        <CornerDownLeft aria-hidden className="size-4" />
      </button>
    </div>
  );
}
