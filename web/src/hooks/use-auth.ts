import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useLocation, useNavigate } from "@tanstack/react-router";
import { useEffect } from "react";
import { authApi } from "@/lib/api";
import { queryKeys } from "@/lib/query-keys";

export function useAuthState() {
  return useQuery({ queryKey: queryKeys.auth, queryFn: authApi.state });
}

export function useSignedIn(): boolean {
  return useAuthState().data?.authenticated === true;
}

export function useAuthGate() {
  const auth = useAuthState();
  const navigate = useNavigate();
  const onLogin = useLocation({
    select: (location) => location.pathname === "/login",
  });
  const authenticated = auth.data?.authenticated;

  useEffect(() => {
    if (authenticated === false && !onLogin) void navigate({ to: "/login" });
    if (authenticated === true && onLogin) void navigate({ to: "/" });
  }, [authenticated, onLogin, navigate]);

  return {
    signedIn: authenticated === true,
    showPage: onLogin ? authenticated === false : authenticated === true,
    // A failed refresh keeps the last answer: the page stays, and the channel reports the outage.
    unreachable: auth.isError && auth.data === undefined,
    retry: () => void auth.refetch(),
  };
}

export function useMarkSignedIn() {
  const queryClient = useQueryClient();
  return () => {
    queryClient.removeQueries({ queryKey: queryKeys.push });
    queryClient.setQueryData(queryKeys.auth, {
      authenticated: true,
      registered: true,
    });
  };
}

export function useLogout() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: authApi.logout,
    onSuccess: () => {
      queryClient.setQueryData(queryKeys.auth, {
        authenticated: false,
        registered: true,
      });
      queryClient.removeQueries({
        predicate: (query) => query.queryKey[0] !== queryKeys.auth[0],
      });
    },
  });
}
