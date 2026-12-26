import { create } from "zustand";
import type { Channel, LinkState } from "@/lib/channel";
import type { Session } from "@/lib/session-schema";

interface ChannelState {
  channel: Channel | null;
  link: LinkState;
  sessions: Record<string, Session[]>;
}

const initial: ChannelState = {
  channel: null,
  link: "connecting",
  sessions: {},
};

export const useChannelStore = create<ChannelState>(() => initial);

export function resetChannelStore() {
  useChannelStore.setState(initial);
}
