import { useContext, useState } from "react";
import { useTranslation } from "react-i18next";
import { OpenPicture } from "@/hooks/use-picture-viewer";
import { sessionsApi, type ConversationSource } from "@/lib/api";
import type { Message } from "@/lib/message-schema";

export function Pictures({
  of,
  from,
}: {
  of: Message;
  from: ConversationSource;
}) {
  const open = useContext(OpenPicture);
  if (of.images === 0) return null;
  return (
    <div className="flex max-w-34 shrink-0 flex-wrap content-start justify-end gap-2 @3xl/page:max-w-70">
      {Array.from({ length: of.images }, (_, index) => (
        <Picture
          key={index}
          url={sessionsApi.pictureUrl(from, of.id, index)}
          open={() => open({ message: of.id, index })}
        />
      ))}
    </div>
  );
}

function Picture({ url, open }: { url: string; open: () => void }) {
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
    <button
      type="button"
      aria-label={t("conversation.image")}
      className="size-16 cursor-zoom-in overflow-hidden border bg-muted focus-visible:outline-2"
      onClick={open}
    >
      <img
        src={url}
        alt=""
        loading="lazy"
        className="size-full object-cover object-top"
        onError={() => setMissing(true)}
      />
    </button>
  );
}
