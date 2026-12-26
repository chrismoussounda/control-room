import { useTranslation } from "react-i18next";
import { type Language, languages, setLanguage } from "@/i18n";

export function useLanguage() {
  const { i18n } = useTranslation();
  const current: Language = i18n.language === "en" ? "en" : "fr";
  const other = languages.find((language) => language !== current) ?? current;

  return { other, switchLanguage: () => setLanguage(other) };
}
