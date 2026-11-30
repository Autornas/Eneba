import { createBrowserRouter } from "react-router";
import { Layout } from "./components/layout/Layout";
import { HomePage } from "./features/home/HomePage";
import { ProductPlaceholderPage } from "./features/product/ProductPlaceholderPage";
import { StorePage } from "./features/store/StorePage";
import { ErrorPage } from "./features/system/ErrorPage";
import { NotFoundPage } from "./features/system/NotFoundPage";
import { StatusPage } from "./features/system/StatusPage";

export const router = createBrowserRouter([
  {
    element: <Layout />,
    errorElement: <ErrorPage />,
    children: [
      { index: true, element: <HomePage /> },
      { path: "store", element: <StorePage /> },
      { path: "product/:slug", element: <ProductPlaceholderPage /> },
      { path: "status", element: <StatusPage /> },
      { path: "*", element: <NotFoundPage /> },
      // Later: cart, checkout, orders (behind sign-in).
    ],
  },
]);
