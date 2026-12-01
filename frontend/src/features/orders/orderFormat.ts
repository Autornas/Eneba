import type { OrderStatus } from "../../api/orders";

export const STATUS_LABEL: Record<OrderStatus, string> = {
  pending: "Processing",
  paid: "Paid",
  fulfilled: "Completed",
  failed: "Payment declined",
  expired: "Expired",
};

export const STATUS_TONE: Record<OrderStatus, string> = {
  pending: "bg-buy/20 text-buy",
  paid: "bg-buy/20 text-buy",
  fulfilled: "bg-accent/20 text-accent",
  failed: "bg-region-local/20 text-region-local",
  expired: "bg-ink-muted/20 text-ink-muted",
};

const dateFmt = new Intl.DateTimeFormat("en-IE", { dateStyle: "medium", timeStyle: "short" });

/** "1 Dec 2026, 14:05" in the viewer's time zone. */
export const formatOrderDate = (iso: string) => dateFmt.format(new Date(iso));
