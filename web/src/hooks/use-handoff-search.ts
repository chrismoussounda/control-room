import { useDeferredValue, useMemo, useState } from "react";
import { partsOf, searchParts } from "@/lib/handoff-parts";

export function useHandoffSearch(whole: string, shown: string) {
  const [wanted, setWanted] = useState("");
  const searched = useDeferredValue(wanted);
  const parts = useMemo(() => partsOf(whole), [whole]);
  const found = useMemo(() => searchParts(parts, searched), [parts, searched]);
  const current = shown ? parts.findIndex(({ title }) => title === shown) : -1;

  return {
    wanted,
    setWanted,
    searching: searched.trim() !== "",
    found,
    others: parts.filter((_, index) => index !== current),
  };
}
