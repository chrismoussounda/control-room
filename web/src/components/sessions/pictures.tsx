import { Dialog } from "@base-ui/react/dialog";
import { X } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { sessionsApi, type ConversationSource } from "@/lib/api";
import type { Message } from "@/lib/message-schema";

export function Pictures({
  of,
  from,
}: {
  of: Message;
  from: ConversationSource;
}) {
  if (of.images === 0) return null;
  return (
    <div className="flex max-w-34 shrink-0 flex-wrap content-start justify-end gap-2 md:max-w-70">
      {Array.from({ length: of.images }, (_, index) => (
        <Picture key={index} url={sessionsApi.pictureUrl(from, of.id, index)} />
      ))}
    </div>
  );
}

function Picture({ url }: { url: string }) {
  const { t } = useTranslation();
  const [missing, setMissing] = useState(false);
  if (missing)
    return (
      <button
        type="button"
        onClick={() => setMissing(false)}
        className="size-16 cursor-pointer border font-sans text-xs underline underline-offset-4"
      >
        {t("conversation.reloadImage")}
      </button>
    );
  return (
    <Dialog.Root>
      <Dialog.Trigger
        aria-label={t("conversation.image")}
        className="size-16 cursor-zoom-in overflow-hidden border bg-muted focus-visible:outline-2"
      >
        <img
          src={url}
          alt=""
          loading="lazy"
          className="size-full object-cover object-top"
          onError={() => setMissing(true)}
        />
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-40 bg-black/85" />
        <Dialog.Popup
          aria-label={t("conversation.picture")}
          className="fixed inset-0 z-50 flex overflow-auto p-4 outline-none"
        >
          <Dialog.Close
            aria-label={t("conversation.closeImage")}
            className="fixed inset-0 cursor-zoom-out"
          />
          <img
            src={url}
            alt=""
            className="pointer-events-none relative m-auto max-h-full max-w-full object-contain"
          />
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
