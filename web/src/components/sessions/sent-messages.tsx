import { useTranslation } from "react-i18next";
import type { SentMessage } from "@/lib/sent-messages";

export function SentMessages({ sent }: { sent: SentMessage[] }) {
  const { t } = useTranslation();
  if (sent.length === 0) return null;
  return (
    <ul
      aria-label={t("conversation.reply.onTheirWay")}
      className="grid gap-3 pb-4"
    >
      {sent.map(({ id, text, accepted }) => (
        <li key={id} className="ml-6 bg-secondary px-3 py-2 @3xl/page:ml-24">
          <p className="mb-1 text-xs text-muted-foreground">
            {t("conversation.you")} ·{" "}
            {t(
              accepted
                ? "conversation.reply.sent"
                : "conversation.reply.sending",
            )}
          </p>
          <p className="break-words whitespace-pre-wrap">{text}</p>
        </li>
      ))}
    </ul>
  );
}
