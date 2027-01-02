import { useLocation, useRouter } from "@tanstack/react-router";
import { useEffect } from "react";
import { coveredByTopBar } from "@/lib/top-bar";
import { useTrailStore } from "@/stores/trail";
import { usePane } from "./use-pane";

export function useTrail() {
  const { pathname, state } = useLocation();
  const visit = useTrailStore((trail) => trail.visit);
  const index = state.__TSR_index;
  useEffect(() => visit(index, pathname), [visit, index, pathname]);
}

export function useBack(): (() => void) | undefined {
  const router = useRouter();
  const pane = usePane();
  const index = useLocation({ select: ({ state }) => state.__TSR_index });
  const before = useTrailStore(({ paths }) => paths[index - 1]);
  if (pane || before === undefined || coveredByTopBar(before)) return undefined;
  return () => router.history.back();
}
