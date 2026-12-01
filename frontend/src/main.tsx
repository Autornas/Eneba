import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider } from "react-router";
import { CartProvider } from "./features/cart/CartContext";
import { retryDelay, shouldRetryQuery } from "./api/resilience";
import { router } from "./routes";
import "./styles/index.css";

// Retry rules (api/resilience.ts): GETs retry only on network errors and 502/503/504, with
// 1-2-4 s backoff; mutations never retry automatically.
const queryClient = new QueryClient({
  defaultOptions: {
    queries: { staleTime: 30_000, refetchOnWindowFocus: false, retry: shouldRetryQuery, retryDelay },
    mutations: { retry: false },
  },
});

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <CartProvider>
        <RouterProvider router={router} />
      </CartProvider>
    </QueryClientProvider>
  </StrictMode>,
);
