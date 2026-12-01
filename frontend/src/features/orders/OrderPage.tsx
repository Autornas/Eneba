import { useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { Link, useLocation, useParams } from "react-router";
import { ApiError } from "../../api/client";
import { getOrder, type Order, type OrderItem } from "../../api/orders";
import { ButtonLink } from "../../components/ui/Button";
import { cx } from "../../lib/cx";
import { formatCents } from "../../lib/money";
import { CheckoutSteps } from "../checkout/CheckoutSteps";
import { NotFoundPage } from "../system/NotFoundPage";
import { STATUS_LABEL, STATUS_TONE, formatOrderDate } from "./orderFormat";
import { useDocumentTitle } from "../../hooks/useDocumentTitle";

/** /orders/:id — one order with its items and, once fulfilled, the bought keys with Copy buttons. */
export function OrderPage() {
  const { id } = useParams();
  const orderId = Number(id);
  const valid = Number.isSafeInteger(orderId) && orderId > 0;
  const justBought = (useLocation().state as { justBought?: boolean } | null)?.justBought === true;

  const q = useQuery({
    queryKey: ["orders", orderId],
    queryFn: () => getOrder(orderId),
    enabled: valid,
    // A pending order (parallel request still running) settles within seconds: poll until then.
    refetchInterval: (query) => (query.state.data && ["pending", "paid"].includes(query.state.data.status) ? 1500 : false),
  });

  const notFound = !valid || (q.error instanceof ApiError && q.error.status === 404);
  // Not on a 404: NotFoundPage sets its own title, and a parent's effect would run after it.
  useDocumentTitle(notFound ? undefined : `Order #${orderId}`);

  if (notFound) {
    // Someone else's order is "not found" too: the API doesn't reveal that it exists.
    return (
      <NotFoundPage
        title="Order not found"
        message="There's no order with this number in your account."
        actions={
          <ButtonLink to="/orders" className="min-h-11">
            My orders
          </ButtonLink>
        }
      />
    );
  }
  if (q.isError) {
    return (
      <p role="alert" className="mx-auto max-w-shell px-4 py-16 text-center">
        Couldn't load this order. <button type="button" onClick={() => void q.refetch()} className="font-bold text-buy underline">Try again</button>
      </p>
    );
  }
  if (q.isPending) {
    return <div className="mx-auto my-8 h-64 max-w-shell animate-pulse bg-card motion-reduce:animate-none" aria-busy aria-label="Loading order" />;
  }

  const o = q.data;
  return (
    <div className="mx-auto max-w-shell px-4 py-8">
      {justBought && o.status === "fulfilled" && (
        <div className="mb-6 flex justify-center bg-subnav px-4 py-4">
          <CheckoutSteps current={3} />
        </div>
      )}
      <nav className="mb-2 text-xs text-ink-muted">
        <Link to="/orders" className="inline-flex min-h-11 items-center hover:underline md:min-h-0">
          My orders
        </Link>{" "}
        / Order #{o.id}
      </nav>
      <header className="flex flex-wrap items-center gap-3">
        <h1 className="text-section font-bold">{justBought && o.status === "fulfilled" ? "Thanks! Here are your keys" : `Order #${o.id}`}</h1>
        <span className={cx("rounded-cta px-2 py-0.5 text-meta font-bold", STATUS_TONE[o.status])}>{STATUS_LABEL[o.status]}</span>
      </header>
      <p className="mt-1 text-xs text-ink-muted">
        Order #{o.id} · {formatOrderDate(o.created_at)}
      </p>
      <StatusNote order={o} />

      <div className="mt-6 grid gap-6 md:grid-cols-[minmax(0,1fr)_300px]">
        <ul className="space-y-3">
          {o.items.map((it) => (
            <ItemCard key={it.offer_id} item={it} fulfilled={o.status === "fulfilled"} />
          ))}
        </ul>
        <aside className="self-start bg-panel p-5">
          <p className="flex items-baseline justify-between">
            <span className="text-sm font-bold">Total paid</span>
            <span className="text-2xl font-extrabold tabular-nums">{o.status === "fulfilled" ? formatCents(o.total_cents) : "—"}</span>
          </p>
          <p className="mt-2 text-xs text-ink-soft">Order total {formatCents(o.total_cents)} · simulated test payment, no money moved.</p>
          <ButtonLink to="/store" variant="outlined" className="mt-4 w-full">
            Continue shopping
          </ButtonLink>
        </aside>
      </div>
    </div>
  );
}

function StatusNote({ order }: { order: Order }) {
  const text: Partial<Record<Order["status"], string>> = {
    pending: "We're confirming your payment. This page updates by itself.",
    paid: "Payment received, delivering your keys…",
    failed: `${order.failure_reason ?? "Payment declined"}. Nothing was charged and no keys were delivered.`,
    expired: "This checkout wasn't finished in time, so its keys went back on sale.",
  };
  const t = text[order.status];
  return t ? (
    <p role="status" className="mt-4 bg-card px-4 py-3 text-sm">
      {t}
    </p>
  ) : null;
}

function ItemCard({ item, fulfilled }: { item: OrderItem; fulfilled: boolean }) {
  return (
    <li className="bg-card p-4">
      <div className="flex gap-4">
        <img src={`/api/covers/${item.product_slug}.svg`} alt="" width={54} height={72} className="h-[72px] w-[54px] shrink-0 object-cover" />
        <div className="min-w-0 flex-1">
          <Link to={`/product/${item.product_slug}`} className="line-clamp-2 py-0.5 text-sm font-bold hover:underline">
            {item.product_name}
          </Link>
          <p className="text-xs text-ink-soft">Sold by {item.seller_name}</p>
          <p className="mt-1 text-xs font-semibold tabular-nums text-ink-muted">
            {item.quantity} × {formatCents(item.unit_price_cents)}
          </p>
        </div>
        <p className="font-extrabold tabular-nums">{formatCents(item.unit_price_cents * item.quantity)}</p>
      </div>
      {fulfilled && item.keys.length > 0 && (
        <ul className="mt-4 space-y-2" aria-label={`Keys for ${item.product_name}`}>
          {item.keys.map((k) => (
            <KeyRow key={k} code={k} />
          ))}
        </ul>
      )}
    </li>
  );
}

function KeyRow({ code }: { code: string }) {
  const [state, setState] = useState<"idle" | "copied" | "failed">("idle");
  const timer = useRef<number | undefined>(undefined);
  useEffect(() => () => window.clearTimeout(timer.current), []);

  async function copy() {
    try {
      await navigator.clipboard.writeText(code);
      setState("copied");
    } catch {
      setState("failed"); // clipboard blocked: the code is selectable, so it can still be copied by hand
    }
    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => setState("idle"), 2000);
  }

  return (
    <li className="flex items-center gap-2 bg-raised p-2 pl-3">
      <code className="min-w-0 flex-1 truncate font-mono text-sm font-bold tracking-wider select-all">{code}</code>
      <button type="button" onClick={() => void copy()} className="min-h-11 shrink-0 rounded-control bg-buy px-3 py-1 text-xs font-bold text-card hover:brightness-95 md:min-h-0">
        {state === "copied" ? "Copied ✓" : state === "failed" ? "Select & copy" : "Copy"}
      </button>
      <span className="sr-only" aria-live="polite">
        {state === "copied" ? "Key copied to clipboard" : ""}
      </span>
    </li>
  );
}
