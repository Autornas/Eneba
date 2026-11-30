import { createBrowserRouter } from "react-router";
import { Layout } from "./components/layout/Layout";
import { CartPage } from "./features/cart/CartPage";
import { HomePage } from "./features/home/HomePage";
import { ProductPage } from "./features/product/ProductPage";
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
      { path: "product/:slug", element: <ProductPage /> },
      { path: "cart", element: <CartPage /> },
      { path: "status", element: <StatusPage /> },
      { path: "*", element: <NotFoundPage /> },
      // Later: checkout and orders (behind sign-in).
    ],
  },
]);
