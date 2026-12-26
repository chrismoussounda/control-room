import { useMutation } from "@tanstack/react-query";
import { useState, type FormEvent } from "react";
import { ApiError, authApi } from "@/lib/api";
import { passkey } from "@/lib/passkey";
import { useAuthState, useMarkSignedIn } from "./use-auth";

type Failure = "code" | "tries" | "hub" | "passkey";

function failureOf(error: Error | null): Failure | undefined {
  if (!error) return undefined;
  if (!(error instanceof ApiError)) return "passkey";
  if (error.status === 403) return "code";
  if (error.status === 429) return "tries";
  return error.status >= 500 ? "hub" : "passkey";
}

export function useLogin() {
  const registered = useAuthState().data?.registered ?? true;
  const signedIn = useMarkSignedIn();
  const [adding, setAdding] = useState(false);
  const [code, setCode] = useState("");
  const signIn = useMutation({
    mutationFn: authApi.login,
    onSuccess: signedIn,
  });
  const register = useMutation({
    mutationFn: authApi.register,
    onSuccess: signedIn,
  });
  const registering = !registered || adding;
  const current = registering ? register : signIn;

  function submit(event: FormEvent) {
    event.preventDefault();
    if (registering) register.mutate(code.trim());
    else signIn.mutate();
  }

  return {
    supported: passkey.supported(),
    registering,
    canSwitch: registered,
    switchMode: () => setAdding(!adding),
    code,
    setCode,
    submit,
    isPending: current.isPending,
    failure: failureOf(current.error),
  };
}
