import {
  authStateSchema,
  passkeyOptionsSchema,
  type AuthState,
} from "@/lib/auth-schema";
import { oneTimeCodeSchema, type OneTimeCode } from "@/lib/machine-schema";
import { passkey } from "@/lib/passkey";
import { call, post } from "./http";

export async function passkeyOptions(path: string, body?: unknown) {
  const response = await call(path, post(body));
  return passkeyOptionsSchema.parse(await response.json()).publicKey;
}

export const authApi = {
  async state(): Promise<AuthState> {
    const response = await call("/api/auth/state");
    return authStateSchema.parse(await response.json());
  },

  async register(code: string): Promise<void> {
    const publicKey = await passkeyOptions("/api/auth/register/begin", {
      code,
    });
    const credential = await passkey.create(publicKey);
    await call("/api/auth/register/finish", post(credential));
  },

  async login(): Promise<void> {
    const publicKey = await passkeyOptions("/api/auth/login/begin");
    const credential = await passkey.get(publicKey);
    await call("/api/auth/login/finish", post(credential));
  },

  async deviceCode(): Promise<OneTimeCode> {
    const response = await call("/api/auth/codes", post());
    return oneTimeCodeSchema.parse(await response.json());
  },

  async logout(): Promise<void> {
    await call("/api/auth/logout", post());
  },
};
