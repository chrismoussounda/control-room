import { useTranslation } from "react-i18next";
import { cn } from "@/lib/utils";

const choice = "min-h-11 px-2 text-sm underline-offset-4";

export function BrowserView({
  large,
  enlarge,
  movesView,
  setMovesView,
}: {
  large: boolean;
  enlarge: (large: boolean) => void;
  movesView: boolean;
  setMovesView: ((moves: boolean) => void) | undefined;
}) {
  const { t } = useTranslation();

  return (
    <div
      className={cn(
        "flex items-center justify-between md:hidden",
        setMovesView ? "basis-full" : "ml-auto",
      )}
    >
      {setMovesView && (
        <div role="group" aria-label={t("browser.finger.title")}>
          {[false, true].map((moves) => (
            <button
              key={String(moves)}
              type="button"
              aria-pressed={movesView === moves}
              className={cn(
                choice,
                movesView === moves
                  ? "font-semibold text-primary underline"
                  : "text-muted-foreground",
              )}
              onClick={() => setMovesView(moves)}
            >
              {t(moves ? "browser.finger.view" : "browser.finger.page")}
            </button>
          ))}
        </div>
      )}
      <button
        type="button"
        aria-pressed={large}
        className={cn(choice, "ml-auto underline")}
        onClick={() => enlarge(!large)}
      >
        {t(large ? "browser.reduce" : "browser.enlarge")}
      </button>
    </div>
  );
}
