export const themes = ["system", "light", "dark"] as const;
export type Theme = (typeof themes)[number];

const storageKey = "regie.theme";

export function readTheme(): Theme {
  const saved = localStorage.getItem(storageKey);
  return themes.includes(saved as Theme) ? (saved as Theme) : "system";
}

export function saveTheme(theme: Theme) {
  localStorage.setItem(storageKey, theme);
}

export function nextTheme(theme: Theme): Theme {
  return themes[(themes.indexOf(theme) + 1) % themes.length];
}

export function isDark(theme: Theme, systemIsDark: boolean): boolean {
  return theme === "dark" || (theme === "system" && systemIsDark);
}

export function systemDarkQuery(): MediaQueryList | undefined {
  // jsdom has no matchMedia.
  return window.matchMedia?.("(prefers-color-scheme: dark)");
}

export function applyTheme(theme: Theme) {
  const dark = isDark(theme, systemDarkQuery()?.matches ?? false);
  document.documentElement.classList.toggle("dark", dark);
}
