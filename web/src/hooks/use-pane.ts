import { createContext, useContext } from "react";

export interface Pane {
  scroller: HTMLElement;
  title?: string;
  active: boolean;
  isActive: () => boolean;
  close: () => void;
  openTerminal: (machineId: string, id: string) => void;
}

const PaneContext = createContext<Pane | undefined>(undefined);

export const PaneProvider = PaneContext.Provider;

// Undefined on a page of its own, which fills the window.
export const usePane = () => useContext(PaneContext);
