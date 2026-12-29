import { useMutation } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { ApiError, sessionsApi } from "@/lib/api";
import type { Session } from "@/lib/session-schema";
import { failureOf } from "./use-reply";

const heldFor = 5_000;

export function useInterrupt(machine: string, session: Session) {
  const since = session.statusSince.getTime();
  // A second Escape would open the rewind menu of a session that has just stopped.
  const [pressedDuring, setPressedDuring] = useState<number>();
  const stop = useMutation({
    mutationFn: (work: Date) =>
      sessionsApi.interrupt({ machine, session: session.id, since: work }),
  });

  useEffect(() => {
    if (pressedDuring === undefined) return;
    const timer = setTimeout(() => setPressedDuring(undefined), heldFor);
    return () => clearTimeout(timer);
  }, [pressedDuring]);

  const offered = session.status === "busy";
  const sameWork = stop.variables?.getTime() === since;
  // Refused means that the session had already stopped.
  const refused = stop.error instanceof ApiError && stop.error.status === 409;
  return {
    offered,
    held: stop.isPending || pressedDuring === since,
    press() {
      setPressedDuring(since);
      stop.mutate(session.statusSince);
    },
    failure:
      offered && sameWork && !refused ? failureOf(stop.error) : undefined,
  };
}
