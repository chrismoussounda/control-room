import { useTranslation } from "react-i18next";
import type { Message } from "@/lib/message-schema";

const note = "block font-sans text-sm italic opacity-70";

export function Cut({ of }: { of: Message }) {
  const { t } = useTranslation();
  if (!of.cut) return null;
  return <span className={note}>{t("conversation.cut")}</span>;
}
