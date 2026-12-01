import { ApiError, api, postJson } from "./client";

// Mirrors backend/internal/orders/model.go. Prices are integer cents.

export const ORDER_STATUSES = ["pending", "paid", "fulfilled", "failed", "expired"] as const;
export type OrderStatus = (typeof ORDER_STATUSES)[number];

/** The two simulated payments. There is deliberately no card payment (see docs/architecture.md "Checkout"). */
export type PaymentChoice = "success" | "decline";

export type CheckoutLine = { offer_id: number; quantity: number }; // no price: the server decides

export type OrderItem = {
  offer_id: number;
  product_slug: string;
  product_name: string; // copied at purchase time
  seller_name: string; // copied at purchase time
  quantity: number;
  unit_price_cents: number; // the price paid, not today's price
  keys: string[]; // only once fulfilled
};

export type Order = {
  id: number;
  status: OrderStatus;
  total_cents: number;
  failure_reason: string | null;
  created_at: string;
  paid_at: string | null;
  fulfilled_at: string | null;
  items: OrderItem[];
};

export type OrderSummary = {
  id: number;
  status: OrderStatus;
  total_cents: number;
  item_count: number;
  created_at: string;
};

export type Shortage = { offer_id: number; requested: number; available: number };

/** What a checkout attempt ended in, as the UI needs it. */
export type CheckoutOutcome =
  | { kind: "fulfilled"; order: Order }
  | { kind: "pending"; order: Order } // a parallel request with the same key is still running
  | { kind: "declined"; order: Order }
  | { kind: "short"; shortages: Shortage[] }
  | { kind: "expired" }
  | { kind: "conflict"; message: string } // 422: key reused for another cart
  | { kind: "unauthorized" };

const isRecord = (v: unknown): v is Record<string, unknown> => typeof v === "object" && v !== null;

/**
 * POST /api/checkout. Expected business outcomes (declined, out of stock, ...) come back as values;
 * only "we don't know what happened" (network error, 5xx) is thrown, because only then is retrying
 * with the SAME Idempotency-Key the right move.
 */
export async function checkout(items: CheckoutLine[], payment: PaymentChoice, idempotencyKey: string): Promise<CheckoutOutcome> {
  try {
    const body = await postJson<{ order: Order }>("/checkout", { items, payment }, { "Idempotency-Key": idempotencyKey });
    return body.order.status === "fulfilled" ? { kind: "fulfilled", order: body.order } : { kind: "pending", order: body.order };
  } catch (err) {
    if (!(err instanceof ApiError)) throw err;
    const body = err.body;
    if (err.status === 401) return { kind: "unauthorized" };
    if (err.status === 402 && isRecord(body) && isRecord(body.order)) return { kind: "declined", order: body.order as Order };
    if (err.status === 409 && isRecord(body) && Array.isArray(body.shortages)) {
      return { kind: "short", shortages: body.shortages as Shortage[] };
    }
    if (err.status === 409) return { kind: "expired" };
    if (err.status === 422) return { kind: "conflict", message: err.message };
    throw err;
  }
}

export const listOrders = async () => (await api<{ orders: OrderSummary[] }>("/orders")).orders;

export const getOrder = (id: number) => api<Order>(`/orders/${id}`);
