import {
  MutationCache,
  QueryCache,
  QueryClient,
  type DefaultOptions,
} from "@tanstack/react-query";
import { ApiError } from "./api/errors";
import { queryKeys } from "./query-keys";

// A 401 means the login ended: asking for the state again is what sends the page to the login screen.
export function createQueryClient(queries: DefaultOptions["queries"]) {
  const loginEnded = (error: Error) => {
    if (error instanceof ApiError && error.status === 401)
      void client.invalidateQueries({ queryKey: queryKeys.auth });
  };
  const client: QueryClient = new QueryClient({
    queryCache: new QueryCache({ onError: loginEnded }),
    mutationCache: new MutationCache({ onError: loginEnded }),
    defaultOptions: { queries },
  });
  return client;
}
