import type { Orientation } from "react-resizable-panels";
import { cn } from "@/lib/utils";

export const separator = (orientation: Orientation) =>
  cn(
    "bg-border transition-colors outline-none hover:bg-primary focus-visible:bg-primary data-[separator=active]:bg-primary",
    orientation === "horizontal" ? "w-px" : "h-px",
  );
