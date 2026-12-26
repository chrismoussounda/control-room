import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { pushApi } from "@/lib/api";
import {
  keptSubscription,
  pushBlocked,
  pushSupported,
  subscribe,
  unsubscribe,
} from "@/lib/push";
import { queryKeys } from "@/lib/query-keys";

// The hub drops a subscription with the login it was made under, so each login takes over the one
// the device still has.
export function useDeviceNotified(signedIn: boolean) {
  const [supported] = useState(pushSupported);
  return useQuery({
    queryKey: queryKeys.push,
    queryFn: async () => {
      const publicKey = await pushApi.publicKey();
      const subscription = await keptSubscription(publicKey);
      if (subscription) await pushApi.subscribe(subscription);
      return { publicKey, on: subscription !== null };
    },
    enabled: supported && signedIn,
    staleTime: Infinity,
  });
}

export function useNotifications() {
  const queryClient = useQueryClient();
  const [supported] = useState(pushSupported);
  const check = useDeviceNotified(true);
  const device = check.data;

  const toggle = useMutation({
    mutationFn: async ({ publicKey, on }: NonNullable<typeof device>) => {
      if (on) {
        // The browser first: a subscription it kept would be taken for one the user wants.
        await unsubscribe();
        await pushApi.unsubscribe();
      } else await pushApi.subscribe(await subscribe(publicKey));
      return { publicKey, on: !on };
    },
    onSuccess: (changed) => queryClient.setQueryData(queryKeys.push, changed),
  });

  return {
    supported,
    on: device?.on === true,
    unchecked: check.isError,
    toggle: () => (device ? toggle.mutate(device) : void check.refetch()),
    disabled: check.isPending || toggle.isPending,
    failure: check.isError
      ? ("unchecked" as const)
      : toggle.isError
        ? pushBlocked()
          ? ("blocked" as const)
          : ("failed" as const)
        : undefined,
  };
}
