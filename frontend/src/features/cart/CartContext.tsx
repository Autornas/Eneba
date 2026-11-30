import { createContext, useContext, useEffect, useMemo, useReducer, type ReactNode } from "react";
import { CART_STORAGE_KEY, cartCount, cartReducer, emptyCart, parseCart, serializeCart, type CartAction, type CartState } from "./cartReducer";

// localStorage can be missing or throw (private mode, blocked storage, quota). The cart then
// simply lives in memory for this tab instead of breaking the page.
function readStorage(): string | null {
  try {
    return window.localStorage.getItem(CART_STORAGE_KEY);
  } catch {
    return null;
  }
}

function writeStorage(state: CartState) {
  try {
    window.localStorage.setItem(CART_STORAGE_KEY, serializeCart(state));
  } catch {
    // ignore: in-memory cart still works
  }
}

type CartContextValue = {
  cart: CartState;
  count: number;
  dispatch: (action: CartAction) => void;
};

const CartContext = createContext<CartContextValue | null>(null);

export function CartProvider({ children }: { children: ReactNode }) {
  const [cart, dispatch] = useReducer(cartReducer, emptyCart, () => parseCart(readStorage()));

  // Persist after every change (the reducer returns the same object when nothing changed).
  useEffect(() => {
    writeStorage(cart);
  }, [cart]);

  // Another tab changed the cart: pick it up so both tabs show the same count.
  useEffect(() => {
    const onStorage = (e: StorageEvent) => {
      if (e.key === CART_STORAGE_KEY) dispatch({ type: "replace", state: parseCart(e.newValue) });
    };
    window.addEventListener("storage", onStorage);
    return () => window.removeEventListener("storage", onStorage);
  }, []);

  const value = useMemo(() => ({ cart, count: cartCount(cart), dispatch }), [cart]);
  return <CartContext.Provider value={value}>{children}</CartContext.Provider>;
}

export function useCart(): CartContextValue {
  const ctx = useContext(CartContext);
  if (!ctx) throw new Error("useCart must be used inside <CartProvider>");
  return ctx;
}
