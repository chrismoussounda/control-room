import { LoaderCircle, SendHorizontal } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";

export function SendButton({
  isSending,
  canSend,
}: {
  isSending: boolean;
  canSend: boolean;
}) {
  const { t } = useTranslation();
  const ready = canSend && !isSending;
  return (
    <Button
      type="submit"
      variant={ready ? "default" : "outline"}
      className="size-11"
      aria-label={t(
        isSending ? "conversation.reply.sending" : "conversation.reply.send",
      )}
      disabled={!ready}
    >
      {isSending ? (
        <LoaderCircle aria-hidden className="animate-spin" />
      ) : (
        <SendHorizontal aria-hidden />
      )}
    </Button>
  );
}
