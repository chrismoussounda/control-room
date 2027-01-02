import { createContext, useContext } from "react";

export interface Pane {
  scroller: HTMLElement;
  title?: string;
  isActive: () => boolean;
  close: () => void;
}

const PaneContext = createContext<Pane | undefined>(undefined);

export const PaneProvider = PaneContext.Provider;

// Undefined on a page of its own, which fills the window.
export const usePane = () => useContext(PaneContext);
