import { channelUrl } from "@/lib/channel";

export const channelApi = {
  open(): WebSocket {
    return new WebSocket(channelUrl(window.location.origin));
  },
};
