import { create } from "zustand";
import { persist } from "zustand/middleware";

interface MachineChoice {
  selected: string | null;
  select: (machine: string | null) => void;
}

export const useMachineStore = create<MachineChoice>()(
  persist(
    (set) => ({
      selected: null,
      select: (machine) => set({ selected: machine }),
    }),
    { name: "regie.machine" },
  ),
);
