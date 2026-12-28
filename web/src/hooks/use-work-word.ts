import { useTranslation } from "react-i18next";
import { useNow } from "./use-now";

const wordEvery = 6_000;

export function useWorkWord(since: Date): string {
  const { t } = useTranslation();
  const now = useNow(1000);
  const words = t("conversation.work.words", { returnObjects: true });
  const turn = Math.floor((now.getTime() - since.getTime()) / wordEvery);
  return words[Math.max(turn, 0) % words.length];
}
