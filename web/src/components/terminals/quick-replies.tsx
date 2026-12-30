import { CornerDownLeft, PenLine } from "lucide-react";
import { useTranslation } from "react-i18next";
import { useQuickReplies } from "@/hooks/use-quick-replies";
import { touchBar, touchKey } from "./touch-bar";

const choices = ["1", "2", "3", "4"] as const;

type QuickReply = (typeof choices)[number] | "enter";

export function QuickReplies({
  press,
  disabled,
  className = touchBar,
  options = choices.length,
  writeOwn,
}: {
  press: (reply: QuickReply) => void;
  disabled: boolean;
  className?: string;
  options?: number;
  // Opens a field for the free answer, which comes after the options.
  writeOwn?: () => void;
}) {
  const { t } = useTranslation();
  const { choose, held } = useQuickReplies(press);

  return (
    <div
      role="toolbar"
      aria-label={t("terminals.replies.title")}
      className={`${className} auto-cols-fr grid-flow-col`}
      onMouseDown={(event) => event.preventDefault()}
    >
      {choices.slice(0, options).map((choice) => (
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
      {writeOwn && (
        <button
          type="button"
          className={`${touchKey} gap-1 font-semibold`}
          aria-label={t("terminals.replies.own")}
          disabled={disabled || held}
          onClick={writeOwn}
        >
          {options + 1}
          <PenLine aria-hidden className="size-4" />
        </button>
      )}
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
