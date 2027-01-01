import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { useBrowserControl } from "@/hooks/use-browser-control";
import { useBrowserPicture } from "@/hooks/use-browser-picture";
import { useBrowserSpace, useSpaceLabel } from "@/hooks/use-browser-spaces";
import { cn } from "@/lib/utils";
import { BrowserKeys } from "./browser-keys";
import { BrowserSize } from "./browser-size";
import { BrowserView } from "./browser-view";

export function BrowserScreen({
  machineId,
  id,
}: {
  machineId: string;
  id: string;
}) {
  const { t } = useTranslation();
  const space = useBrowserSpace(machineId, id);
  const label = useSpaceLabel();
  const { picture, state } = useBrowserPicture(machineId, id);
  const [movesView, setMovesView] = useState(false);
  const yours = (space?.yours ?? false) && state !== "gone";
  const {
    act,
    open,
    draft,
    setDraft,
    write,
    toggle,
    wheel,
    handlers,
    failure,
  } = useBrowserControl(machineId, id, yours, {
    pageHeight: space?.height,
    fingerScrolls: !movesView,
  });
  const [large, setLarge] = useState(false);
  const title = space ? label(space).title : t("browser.one");

  return (
    <section className="flex flex-1 flex-col">
      <div className="flex flex-wrap items-baseline gap-x-4 border-b border-rule">
        <Link
          to="/"
          className="min-h-11 py-3 text-sm text-muted-foreground underline underline-offset-4"
        >
          {t("browser.back")}
        </Link>
        <h1 className="min-w-0 font-heading text-lg font-semibold break-words">
          {title}
        </h1>
        <p role="status" className="ml-auto text-sm text-muted-foreground">
          {t(`browser.state.${state}`)}
        </p>
      </div>
      {space && state !== "gone" && (
        <div className="sticky top-0 z-10 -mx-4 flex flex-wrap items-center gap-x-3 border-b border-rule bg-background px-4 py-2 md:mx-0 md:px-0">
          <p className="min-w-0 flex-1 truncate font-mono text-sm text-muted-foreground">
            {space.url}
          </p>
          <Button
            type="button"
            variant={yours ? "outline" : "default"}
            className="h-11 px-4"
            onClick={toggle}
          >
            {yours ? t("browser.give") : t("browser.take")}
          </Button>
          <BrowserView
            large={large}
            // Enlarged, the page is wider than the screen: the finger first has to move over it.
            enlarge={(next) => {
              setLarge(next);
              setMovesView(next);
            }}
            movesView={movesView}
            setMovesView={yours ? setMovesView : undefined}
          />
        </div>
      )}
      {failure && (
        <p role="alert" className="py-2 font-semibold text-destructive">
          {t(`browser.failure.${failure}`)}
        </p>
      )}
      {picture && state !== "gone" && (
        <>
          <div
            className={cn(
              "-mx-4 overflow-x-auto md:mx-0",
              // Leaves room around it for a finger to scroll the app itself.
              yours &&
                "max-h-[65svh] overflow-y-auto outline-2 outline-primary md:max-h-none md:overflow-y-visible",
            )}
          >
            <img
              ref={wheel}
              src={picture}
              alt={t("browser.picture", { title })}
              tabIndex={yours ? 0 : undefined}
              aria-description={yours ? t("browser.leave") : undefined}
              draggable={false}
              className={cn(
                "max-w-none select-none md:w-auto md:max-w-full",
                large ? "w-[250%]" : "w-full",
                yours && "cursor-crosshair",
                // Sideways, a finger still moves the enlarged picture.
                yours && !movesView && "touch-pan-x",
              )}
              {...handlers}
            />
          </div>
        </>
      )}
      {yours && space?.width && space.height && (
        <BrowserSize
          width={space.width}
          height={space.height}
          resize={(size) => act({ do: "size", ...size })}
        />
      )}
      {yours && (
        <BrowserKeys
          act={act}
          open={open}
          draft={draft}
          setDraft={setDraft}
          write={write}
        />
      )}
    </section>
  );
}
