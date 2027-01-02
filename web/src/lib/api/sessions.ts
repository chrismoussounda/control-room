import {
  messagePageSchema,
  messageSchema,
  type Message,
  type MessagePage,
} from "@/lib/message-schema";
import { askedSchema, type Asked } from "@/lib/asked-schema";
import { asideSchema, type AsideExchange } from "@/lib/aside-schema";
import { commandsResponseSchema, type Command } from "@/lib/command-schema";
import { openDialogSchema, type OpenDialog } from "@/lib/dialog-schema";
import { modeResponseSchema, type Mode } from "@/lib/mode-schema";
import {
  subagentsResponseSchema,
  type SubagentReport,
} from "@/lib/subagent-schema";
import { terminalSchema, type Terminal } from "@/lib/terminal-schema";
import { usageSchema, type Usage } from "@/lib/usage-schema";
import { ApiError } from "./errors";
import { call, machinePath, post } from "./http";

export type MessagePosition = { transcript: string } & (
  { after: number } | { before: number }
);

export type ConversationSource = {
  machine: string;
  session: string;
  subagent?: string;
  transcript: string;
};

const ofSubagent = (subagent: string | undefined): Record<string, string> =>
  subagent ? { subagent } : {};

const sourceQuery = ({ transcript, subagent }: ConversationSource) =>
  new URLSearchParams({ transcript, ...ofSubagent(subagent) });

export const quickChoices = ["1", "2", "3", "4"] as const;
export type QuickChoice = (typeof quickChoices)[number] | "enter";

const reply = (machine: string, session: string, body: unknown) =>
  call(
    `${machinePath(machine)}/sessions/${encodeURIComponent(session)}/reply`,
    post(body),
  );

const modePath = (input: { machine: string; session: string }) =>
  `${machinePath(input.machine)}/sessions/${encodeURIComponent(input.session)}/mode`;

const questionsPath = (input: { machine: string; session: string }) =>
  `${machinePath(input.machine)}/sessions/${encodeURIComponent(input.session)}/questions`;

const asidePath = (input: { machine: string; session: string }) =>
  `${machinePath(input.machine)}/sessions/${encodeURIComponent(input.session)}/aside`;

export const sessionsApi = {
  pictureUrl(from: ConversationSource, message: string, index: number): string {
    return `${machinePath(from.machine)}/sessions/${encodeURIComponent(from.session)}/images/${encodeURIComponent(message)}/${index}?${sourceQuery(from)}`;
  },

  async messages(input: {
    machine: string;
    session: string;
    subagent?: string;
    at?: MessagePosition;
  }): Promise<MessagePage> {
    const query = new URLSearchParams(ofSubagent(input.subagent));
    for (const [name, value] of Object.entries(input.at ?? {}))
      query.set(name, String(value));
    const response = await call(
      `${machinePath(input.machine)}/sessions/${encodeURIComponent(input.session)}/messages?${query}`,
    );
    return messagePageSchema.parse(await response.json());
  },

  async wholeMessage(from: ConversationSource, id: string): Promise<Message> {
    const response = await call(
      `${machinePath(from.machine)}/sessions/${encodeURIComponent(from.session)}/messages/${encodeURIComponent(id)}?${sourceQuery(from)}`,
    );
    return messageSchema.parse(await response.json());
  },

  // The agent answers 202 when a question opened before it could press Enter on the typed text.
  async say(input: {
    machine: string;
    session: string;
    subagent?: string;
    text: string;
  }) {
    const response = await reply(input.machine, input.session, {
      text: input.text,
      ...ofSubagent(input.subagent),
    });
    return { entered: response.status !== 202 };
  },

  async choose(input: {
    machine: string;
    session: string;
    choice: QuickChoice;
    since: Date;
  }) {
    await reply(input.machine, input.session, {
      choice: input.choice,
      since: input.since,
    });
  },

  async answer(input: {
    machine: string;
    session: string;
    text: string;
    free: number;
    since: Date;
  }) {
    const response = await reply(input.machine, input.session, {
      text: input.text,
      free: input.free,
      since: input.since,
    });
    return { entered: response.status !== 202 };
  },

  async interrupt(input: { machine: string; session: string; since: Date }) {
    await reply(input.machine, input.session, {
      choice: "interrupt",
      since: input.since,
    });
  },

  async toBackground(input: { machine: string; session: string; since: Date }) {
    await reply(input.machine, input.session, {
      choice: "background",
      since: input.since,
    });
  },

  async sendNow(input: { machine: string; session: string; since: Date }) {
    await reply(input.machine, input.session, {
      choice: "now",
      since: input.since,
    });
  },

  async asked(input: {
    machine: string;
    session: string;
  }): Promise<Asked | null> {
    try {
      const response = await call(questionsPath(input));
      return askedSchema.parse(await response.json());
    } catch (error) {
      if (error instanceof ApiError && error.status === 404) return null;
      throw error;
    }
  },

  async answerAsked(input: {
    machine: string;
    session: string;
    id: string;
    answers: Record<string, string>;
  }) {
    await call(
      `${questionsPath(input)}/${encodeURIComponent(input.id)}`,
      post({ answers: input.answers }),
    );
  },

  async ask(input: { machine: string; session: string; question: string }) {
    await call(asidePath(input), post({ question: input.question }));
  },

  async asides(input: {
    machine: string;
    session: string;
  }): Promise<AsideExchange[]> {
    const response = await call(asidePath(input));
    return asideSchema.parse(await response.json()).exchanges;
  },

  async commands(input: {
    machine: string;
    session: string;
  }): Promise<Command[]> {
    const response = await call(
      `${machinePath(input.machine)}/sessions/${encodeURIComponent(input.session)}/commands`,
    );
    return commandsResponseSchema.parse(await response.json()).commands;
  },

  async dialog(input: {
    machine: string;
    session: string;
  }): Promise<OpenDialog> {
    const response = await call(
      `${machinePath(input.machine)}/sessions/${encodeURIComponent(input.session)}/dialog`,
    );
    return openDialogSchema.parse(await response.json());
  },

  async usage(input: {
    machine: string;
    session: string;
  }): Promise<Usage | null> {
    try {
      const response = await call(
        `${machinePath(input.machine)}/sessions/${encodeURIComponent(input.session)}/usage`,
      );
      return usageSchema.parse(await response.json());
    } catch (error) {
      if (error instanceof ApiError && error.status === 404) return null;
      throw error;
    }
  },

  async subagents(input: {
    machine: string;
    session: string;
  }): Promise<SubagentReport[]> {
    try {
      const response = await call(
        `${machinePath(input.machine)}/sessions/${encodeURIComponent(input.session)}/subagents`,
      );
      return subagentsResponseSchema.parse(await response.json()).subagents;
    } catch (error) {
      // An agent of before does not know the route.
      if (error instanceof ApiError && error.status === 404) return [];
      throw error;
    }
  },

  async mode(input: { machine: string; session: string }): Promise<Mode> {
    const response = await call(modePath(input));
    return modeResponseSchema.parse(await response.json()).mode;
  },

  async nextMode(input: { machine: string; session: string }): Promise<Mode> {
    const response = await call(modePath(input), post({}));
    return modeResponseSchema.parse(await response.json()).mode;
  },

  async takeOver(input: {
    machine: string;
    session: string;
    confirmed: boolean;
  }): Promise<Terminal> {
    const response = await call(
      `${machinePath(input.machine)}/sessions/${encodeURIComponent(input.session)}/takeover`,
      post({ confirmed: input.confirmed }),
    );
    return terminalSchema.parse(await response.json());
  },
};
