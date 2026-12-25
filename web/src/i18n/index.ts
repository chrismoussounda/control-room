import i18n from "i18next";
import { initReactI18next } from "react-i18next";
import { en } from "./en";
import { fr } from "./fr";

export const languages = ["fr", "en"] as const;
export type Language = (typeof languages)[number];

const storageKey = "regie.language";

function startLanguage(): Language {
  const saved = localStorage.getItem(storageKey);
  if (saved === "fr" || saved === "en") return saved;
  return navigator.language.startsWith("en") ? "en" : "fr";
}

export function setLanguage(language: Language) {
  localStorage.setItem(storageKey, language);
  void i18n.changeLanguage(language);
}

void i18n.use(initReactI18next).init({
  resources: { fr: { translation: fr }, en: { translation: en } },
  lng: startLanguage(),
  fallbackLng: "fr",
  interpolation: { escapeValue: false },
});

declare module "i18next" {
  interface CustomTypeOptions {
    resources: { translation: typeof fr };
  }
}

export default i18n;
