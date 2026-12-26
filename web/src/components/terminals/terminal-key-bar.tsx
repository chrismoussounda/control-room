import { ArrowDown, ArrowLeft, ArrowRight, ArrowUp } from "lucide-react";
import { useTranslation } from "react-i18next";
import type { TerminalKey } from "@/lib/terminal-keys";
import { cn } from "@/lib/utils";

const words = ["escape", "tab", "backTab"] as const;
const arrows = [
  ["left", ArrowLeft],
  ["up", ArrowUp],
  ["down", ArrowDown],
  ["right", ArrowRight],
] as const;

const button =
  "flex h-11 items-center justify-center text-sm text-foreground select-none active:bg-muted disabled:text-muted-foreground";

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
      className="-mx-4 grid touch-manipulation grid-cols-9 border-t border-rule md:mx-0 md:hidden md:pointer-coarse:grid"
      // A button that takes the focus from the terminal would close the phone's keyboard.
      onMouseDown={(event) => event.preventDefault()}
    >
      {words.map((key) => (
        <button
          key={key}
          type="button"
          className={button}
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
          button,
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
        className={button}
        aria-label={t("terminals.keys.interrupt")}
        disabled={disabled}
        onClick={() => press("interrupt")}
      >
        ^C
      </button>
      {arrows.map(([key, Icon]) => (
        <button
          key={key}
          type="button"
          className={button}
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
