import {
  approvalsSchema,
  wholeApprovalSchema,
  type Approval,
  type WholeApproval,
} from "@/lib/approval-schema";
import {
  checkLogSchema,
  checksSchema,
  type Check,
  type CheckLog,
} from "@/lib/check-schema";
import { passkey } from "@/lib/passkey";
import { passkeyOptions } from "./auth";
import { call, machinePath, post } from "./http";

const approvalPath = (machine: string, id: string) =>
  `${machinePath(machine)}/approvals/${encodeURIComponent(id)}`;

export const approvalsApi = {
  async list(machine: string): Promise<Approval[]> {
    const response = await call(`${machinePath(machine)}/approvals`);
    return approvalsSchema.parse(await response.json()).approvals;
  },

  async get(machine: string, id: string): Promise<WholeApproval> {
    const response = await call(approvalPath(machine, id));
    return wholeApprovalSchema.parse(await response.json());
  },

  async checks(machine: string, id: string): Promise<Check[]> {
    const response = await call(`${approvalPath(machine, id)}/checks`);
    return checksSchema.parse(await response.json()).checks;
  },

  async checkLog(machine: string, id: string, at: number): Promise<CheckLog> {
    const response = await call(
      `${approvalPath(machine, id)}/checks/${at}/log`,
    );
    return checkLogSchema.parse(await response.json());
  },

  async answer(input: {
    machine: string;
    id: string;
    yes: boolean;
    word: string;
  }): Promise<void> {
    await call(
      `${approvalPath(input.machine, input.id)}/answer`,
      post({ yes: input.yes, word: input.word }),
    );
  },

  async yesWithPasskey(input: {
    machine: string;
    id: string;
    word: string;
    seal: string;
  }): Promise<void> {
    const path = `${approvalPath(input.machine, input.id)}/passkey`;
    const publicKey = await passkeyOptions(`${path}/begin`, {
      word: input.word,
      seal: input.seal,
    });
    await call(`${path}/finish`, post(await passkey.get(publicKey)));
  },
};
