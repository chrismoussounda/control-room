import { vi } from "vitest";

const windowMatching = (words: string) =>
  vi.stubGlobal("matchMedia", (query: string) => ({
    matches: query.includes(words),
    addEventListener: () => {},
    removeEventListener: () => {},
  }));

export const onAPhone = () => windowMatching("max-width");
export const onADesk = () => windowMatching("min-width");
