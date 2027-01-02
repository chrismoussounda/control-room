import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";

interface Trail {
  paths: Record<number, string>;
  visit: (index: number, path: string) => void;
}

// The history of the browser does not tell which page a step back leads to.
export const useTrailStore = create<Trail>()(
  persist(
    (set) => ({
      paths: {},
      visit: (index, path) =>
        set(({ paths }) => ({ paths: { ...paths, [index]: path } })),
    }),
    { name: "regie.trail", storage: createJSONStorage(() => sessionStorage) },
  ),
);
