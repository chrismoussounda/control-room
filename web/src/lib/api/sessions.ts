import { messagePageSchema, type MessagePage } from "@/lib/message-schema";
import { call, machinePath } from "./http";

export type MessagePosition = { transcript: string } & (
  { after: number } | { before: number }
);

export const sessionsApi = {
  async messages(input: {
    machine: string;
    session: string;
    at?: MessagePosition;
  }): Promise<MessagePage> {
    const query = new URLSearchParams(
      Object.entries(input.at ?? {}).map(([name, value]) => [
        name,
        String(value),
      ]),
    );
    const response = await call(
      `${machinePath(input.machine)}/sessions/${encodeURIComponent(input.session)}/messages?${query}`,
    );
    return messagePageSchema.parse(await response.json());
  },
};
