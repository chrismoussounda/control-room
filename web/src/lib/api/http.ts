import { ApiError } from "./errors";

export async function call(path: string, init?: RequestInit) {
  const response = await fetch(new URL(path, window.location.origin), init);
  if (!response.ok) throw new ApiError(response.status);
  return response;
}

export function post(body?: unknown): RequestInit {
  if (body === undefined) return { method: "POST" };
  return {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  };
}

export function put(body: unknown): RequestInit {
  return { ...post(body), method: "PUT" };
}

export const machinePath = (machine: string) =>
  `/api/machines/${encodeURIComponent(machine)}`;
