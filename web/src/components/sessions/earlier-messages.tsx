import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import type { useSessionMessages } from "@/hooks/use-session-messages";

export function EarlierMessages({
  messages,
}: {
  messages: ReturnType<typeof useSessionMessages>;
}) {
  const { t } = useTranslation();
  return (
    <>
      {messages.hasOlder && (
        <Button
          variant="outline"
          className="mt-4 h-11 self-center px-4 text-base"
          disabled={messages.loadingOlder}
          onClick={messages.loadOlder}
        >
          {t("conversation.older")}
        </Button>
      )}
      {messages.olderFailed && (
        <p role="alert" className="pt-2 text-center text-sm text-destructive">
          {t("conversation.olderFailed")}
        </p>
      )}
      {messages.isPending && (
        <div
          role="status"
          aria-label={t("conversation.loading")}
          className="pt-6"
        >
          <Skeleton className="h-12 w-full rounded-none" />
        </div>
      )}
    </>
  );
}
