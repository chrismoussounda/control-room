import { X } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { SendButton } from "./send-button";

export function FreeAnswer({
  send,
  cancel,
  isSending,
}: {
  send: (text: string) => void;
  cancel: () => void;
  isSending: boolean;
}) {
  const { t } = useTranslation();
  const [text, setText] = useState("");

  return (
    <form
      aria-label={t("conversation.reply.answerTitle")}
      className="flex items-end gap-2 py-2"
      onSubmit={(event) => {
        event.preventDefault();
        if (text.trim() && !isSending) send(text);
      }}
    >
      <Button
        type="button"
        variant="outline"
        className="size-11"
        aria-label={t("conversation.reply.backToChoices")}
        onClick={cancel}
      >
        <X aria-hidden />
      </Button>
      <textarea
        autoFocus
        aria-label={t("conversation.reply.answer")}
        placeholder={t("conversation.reply.answer")}
        className="field-sizing-content max-h-40 min-h-11 min-w-0 flex-1 resize-none border bg-background p-2 text-base"
        rows={1}
        value={text}
        readOnly={isSending}
        onChange={(event) => setText(event.target.value)}
      />
      <SendButton isSending={isSending} canSend={text.trim() !== ""} />
    </form>
  );
}
