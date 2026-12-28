import { useTranslation } from "react-i18next";
import { useWholeMessage } from "@/hooks/use-whole-message";
import type { ConversationSource } from "@/lib/api";
import type { Message } from "@/lib/message-schema";

type Props = { of: Message; from: ConversationSource };

export function Cut({ of, from }: Props) {
  const { t } = useTranslation();
  if (!of.cut) return null;
  if (of.whole)
    return (
      <span className="block font-sans text-sm italic opacity-70">
        {t("conversation.cut")}
      </span>
    );
  return <ShowAll of={of} from={from} />;
}

function ShowAll({ of, from }: Props) {
  const { t } = useTranslation();
  const whole = useWholeMessage(from, of.id);
  return (
    <span className="block font-sans text-sm">
      <button
        type="button"
        disabled={whole.isPending}
        onClick={() => whole.mutate()}
        className="min-h-11 cursor-pointer font-semibold underline underline-offset-4 disabled:opacity-70 md:min-h-8"
      >
        {t(
          whole.isPending ? "conversation.loadingAll" : "conversation.showAll",
        )}
      </button>
      {whole.isError && (
        <span role="alert" className="ml-3 italic">
          {t("conversation.showAllFailed")}
        </span>
      )}
    </span>
  );
}
