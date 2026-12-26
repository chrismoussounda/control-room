import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider, createRouter } from "@tanstack/react-router";
import { routeTree } from "./routeTree.gen";
import "./i18n";
import "./index.css";
import { tellWorkerTheAddress } from "./lib/push";
import { createQueryClient } from "./lib/query-client";
import { applyTheme, readTheme } from "./lib/theme";

applyTheme(readTheme());
tellWorkerTheAddress();

const queryClient = createQueryClient({
  retry: false,
  refetchOnWindowFocus: false,
});

const router = createRouter({ routeTree });

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}

createRoot(document.getElementById("root") as HTMLElement).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
);
