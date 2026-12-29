import { CornerDownLeft } from "lucide-react";
import { useTranslation } from "react-i18next";
import { useQuickReplies } from "@/hooks/use-quick-replies";
import { touchBar, touchKey } from "./touch-bar";

const choices = ["1", "2", "3", "4"] as const;

type QuickReply = (typeof choices)[number] | "enter";

export function QuickReplies({
  press,
  disabled,
  className = touchBar,
}: {
  press: (reply: QuickReply) => void;
  disabled: boolean;
  className?: string;
}) {
  const { t } = useTranslation();
  const { choose, held } = useQuickReplies(press);

  return (
    <div
      role="toolbar"
      aria-label={t("terminals.replies.title")}
      className={`${className} grid-cols-5`}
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
