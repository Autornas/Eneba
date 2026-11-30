import { createBrowserRouter } from "react-router";
import { Layout } from "./components/layout/Layout";
import { HomePage } from "./features/home/HomePage";

export const router = createBrowserRouter([
  {
    element: <Layout />,
    children: [
      { index: true, element: <HomePage /> },
      // { path: "store", element: <StorePage /> },
      // { path: "search", element: <SearchPage /> },
      // { path: "product/:slug", element: <ProductPage /> },
      // { path: "cart", element: <CartPage /> },
      // { element: <RequireAuth />, children: [checkout, orders] },
    ],
  },
]);
