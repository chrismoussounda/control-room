import { ArrowDown, ArrowLeft, ArrowRight, ArrowUp } from "lucide-react";
import { useTranslation } from "react-i18next";
import type { TerminalKey } from "@/lib/terminal-keys";
import { cn } from "@/lib/utils";
import { touchBar, touchKey } from "./touch-bar";

const words = ["escape", "tab", "backTab"] as const;
const arrows = [
  ["left", ArrowLeft],
  ["up", ArrowUp],
  ["down", ArrowDown],
  ["right", ArrowRight],
] as const;

export function TerminalKeyBar({
  press,
  ctrl,
  toggleCtrl,
  disabled,
}: {
  press: (key: TerminalKey) => void;
  ctrl: boolean;
  toggleCtrl: () => void;
  disabled: boolean;
}) {
  const { t } = useTranslation();

  return (
    <div
      role="toolbar"
      aria-label={t("terminals.keys.title")}
      className={`${touchBar} grid-cols-10`}
      // A button that takes the focus from the terminal would close the phone's keyboard.
      onMouseDown={(event) => event.preventDefault()}
    >
      {words.map((key) => (
        <button
          key={key}
          type="button"
          className={touchKey}
          aria-label={t(`terminals.keys.${key}`)}
          disabled={disabled}
          onClick={() => press(key)}
        >
          {t(`terminals.keys.short.${key}`)}
        </button>
      ))}
      <button
        type="button"
        className={cn(
          touchKey,
          ctrl && "bg-primary text-primary-foreground active:bg-primary",
        )}
        aria-label={t("terminals.keys.ctrl")}
        aria-pressed={ctrl}
        disabled={disabled}
        onClick={toggleCtrl}
      >
        Ctrl
      </button>
      <button
        type="button"
        className={touchKey}
        aria-label={t("terminals.keys.interrupt")}
        disabled={disabled}
        onClick={() => press("interrupt")}
      >
        ^C
      </button>
      <button
        type="button"
        className={touchKey}
        aria-label={t("terminals.keys.background")}
        disabled={disabled}
        onClick={() => press("background")}
      >
        ^B
      </button>
      {arrows.map(([key, Icon]) => (
        <button
          key={key}
          type="button"
          className={touchKey}
          aria-label={t(`terminals.keys.${key}`)}
          disabled={disabled}
          onClick={() => press(key)}
        >
          <Icon aria-hidden className="size-4" />
        </button>
      ))}
    </div>
  );
}
