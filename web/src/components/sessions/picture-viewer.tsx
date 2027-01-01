import { Dialog } from "@base-ui/react/dialog";
import { ChevronLeft, ChevronRight, Minus, Plus, X } from "lucide-react";
import { useRef } from "react";
import { useTranslation } from "react-i18next";
import type { usePictureViewer } from "@/hooks/use-picture-viewer";
import { sessionsApi, type ConversationSource } from "@/lib/api";
import { cn } from "@/lib/utils";

const button = "grid size-11 place-items-center aria-disabled:opacity-40";

export function PictureViewer({
  viewer,
  total,
  hasOlder,
  from,
}: {
  viewer: ReturnType<typeof usePictureViewer>;
  total: number;
  hasOlder: boolean;
  from: ConversationSource;
}) {
  const { t } = useTranslation();
  const viewRef = useRef<HTMLDivElement>(null);
  const { picture, number, isFirst, isLast, go, zoom } = viewer;
  const count = `${number} / ${total}${hasOlder ? "+" : ""}`;

  return (
    <Dialog.Root
      open={picture !== undefined}
      onOpenChange={(open) => !open && viewer.close()}
    >
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-40 bg-black/85" />
        <Dialog.Popup
          aria-label={t("conversation.picture")}
          className="fixed inset-0 z-50 flex flex-col outline-none"
          onKeyDown={(event) => {
            if (event.key === "ArrowLeft") go(-1);
            if (event.key === "ArrowRight") go(1);
            if (event.key === "+") viewer.zoomBy(1, viewRef.current);
            if (event.key === "-") viewer.zoomBy(-1, viewRef.current);
          }}
          {...viewer.swipe}
        >
          <Dialog.Close
            aria-label={t("conversation.closeImage")}
            className="fixed inset-0 cursor-zoom-out"
          />
          <div
            ref={viewRef}
            className={cn(
              "relative min-h-0 flex-1",
              // At its first size, a press beside or on the picture closes it.
              zoom === 1 ? "pointer-events-none" : "overflow-auto",
            )}
          >
            {picture && (
              <img
                // A new element, or the picture before stays until this one has come.
                key={`${picture.message}/${picture.index}`}
                src={sessionsApi.pictureUrl(
                  from,
                  picture.message,
                  picture.index,
                )}
                alt=""
                className="max-w-none object-scale-down p-4"
                style={{ width: `${zoom * 100}%`, height: `${zoom * 100}%` }}
              />
            )}
          </div>
          <div className="relative my-3 flex items-center gap-2 self-center bg-background text-foreground">
            {(total > 1 || hasOlder) && (
              <>
                {/* aria-disabled: a disabled button would lose the focus, and the arrow keys with it. */}
                <button
                  type="button"
                  aria-label={t("conversation.previousImage")}
                  aria-disabled={isFirst}
                  className={button}
                  onClick={() => go(-1)}
                >
                  <ChevronLeft aria-hidden />
                </button>
                <p role="status" className="min-w-14 text-center tabular-nums">
                  {count}
                </p>
                <button
                  type="button"
                  aria-label={t("conversation.nextImage")}
                  aria-disabled={isLast}
                  className={button}
                  onClick={() => go(1)}
                >
                  <ChevronRight aria-hidden />
                </button>
              </>
            )}
            <button
              type="button"
              aria-label={t("conversation.zoomOut")}
              aria-disabled={viewer.isLeast}
              className={button}
              onClick={() => viewer.zoomBy(-1, viewRef.current)}
            >
              <Minus aria-hidden />
            </button>
            <output
              className="min-w-12 text-center text-sm tabular-nums"
              aria-label={t("conversation.zoom")}
            >
              {zoom * 100} %
            </output>
            <button
              type="button"
              aria-label={t("conversation.zoomIn")}
              aria-disabled={viewer.isMost}
              className={button}
              onClick={() => viewer.zoomBy(1, viewRef.current)}
            >
              <Plus aria-hidden />
            </button>
          </div>
          <Dialog.Close
            aria-hidden
            tabIndex={-1}
            className="fixed top-3 right-3 grid size-11 place-items-center bg-background text-foreground"
          >
            <X aria-hidden />
          </Dialog.Close>
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
