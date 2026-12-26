import { pushKeySchema } from "@/lib/push-schema";
import { call } from "./http";

const subscription = "/api/push/subscription";

export const pushApi = {
  async publicKey(): Promise<string> {
    const response = await call("/api/push");
    return pushKeySchema.parse(await response.json()).publicKey;
  },

  async subscribe(device: PushSubscription): Promise<void> {
    await call(subscription, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(device),
    });
  },

  async unsubscribe(): Promise<void> {
    await call(subscription, { method: "DELETE" });
  },
};
