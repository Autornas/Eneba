import { createBrowserRouter } from "react-router";
import { Layout } from "./components/layout/Layout";
import { AuthLayout } from "./features/auth/AuthLayout";
import { AuthPage } from "./features/auth/AuthPage";
import { ProtectedRoute } from "./features/auth/ProtectedRoute";
import { CartPage } from "./features/cart/CartPage";
import { CheckoutLayout } from "./features/checkout/CheckoutLayout";
import { CheckoutPage } from "./features/checkout/CheckoutPage";
import { HomePage } from "./features/home/HomePage";
import { OrderPage } from "./features/orders/OrderPage";
import { OrdersPage } from "./features/orders/OrdersPage";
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
      { path: "status", element: <StatusPage /> },
      {
        // Signed-in only; signed out -> /login?next=<this page>.
        element: <ProtectedRoute />,
        children: [
          { path: "orders", element: <OrdersPage /> },
          { path: "orders/:id", element: <OrderPage /> },
        ],
      },
      { path: "*", element: <NotFoundPage /> },
    ],
  },
  {
    // Cart -> Payment: focused pages with the stepper instead of the store header, like Eneba's.
    element: <CheckoutLayout />,
    errorElement: <ErrorPage />,
    children: [
      { path: "cart", element: <CartPage /> },
      { element: <ProtectedRoute />, children: [{ path: "checkout", element: <CheckoutPage /> }] },
    ],
  },
  {
    // Login/register have their own minimal layout, like the reference.
    element: <AuthLayout />,
    errorElement: <ErrorPage />,
    children: [
      { path: "login", element: <AuthPage mode="login" /> },
      { path: "register", element: <AuthPage mode="register" /> },
    ],
  },
]);
