import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router";
import { listOrders } from "../../api/orders";
import { ButtonLink } from "../../components/ui/Button";
import { cx } from "../../lib/cx";
import { formatCents } from "../../lib/money";
import { STATUS_LABEL, STATUS_TONE, formatOrderDate } from "./orderFormat";
import { useDocumentTitle } from "../../hooks/useDocumentTitle";

/** /orders: the signed-in user's orders, newest first; each row opens the order (and its keys). */
export function OrdersPage() {
  useDocumentTitle("My orders");
  const q = useQuery({ queryKey: ["orders"], queryFn: listOrders });

  return (
    <div className="mx-auto max-w-shell px-4 py-8">
      <h1 className="text-section font-bold">My orders</h1>
      {q.isPending ? (
        <ul className="mt-6 space-y-2" aria-busy>
          {[0, 1, 2].map((i) => (
            <li key={i} className="h-16 animate-pulse bg-card motion-reduce:animate-none" />
          ))}
        </ul>
      ) : q.isError ? (
        <p role="alert" className="mt-6 bg-card p-4 text-sm">
          Couldn't load your orders. <button type="button" onClick={() => void q.refetch()} className="font-bold text-buy underline">Try again</button>
        </p>
      ) : q.data.length === 0 ? (
        <div className="mt-6 flex flex-col items-center gap-4 bg-card px-4 py-12 text-center">
          <p className="text-ink-muted">No orders yet. Your keys will appear here after checkout.</p>
          <ButtonLink to="/store">Browse the store</ButtonLink>
        </div>
      ) : (
        <ul className="mt-6 space-y-2">
          {q.data.map((o) => (
            <li key={o.id}>
              <Link to={`/orders/${o.id}`} className="grid grid-cols-[1fr_auto] items-center gap-x-4 gap-y-1 bg-card p-4 hover:bg-raised sm:grid-cols-[8rem_1fr_auto_auto]">
                <span className="text-sm font-bold">Order #{o.id}</span>
                <span className="text-xs text-ink-muted max-sm:order-3">
                  {formatOrderDate(o.created_at)} · {o.item_count} {o.item_count === 1 ? "key" : "keys"}
                </span>
                <span className={cx("justify-self-start rounded-cta px-2 py-0.5 text-meta font-bold max-sm:order-4", STATUS_TONE[o.status])}>{STATUS_LABEL[o.status]}</span>
                <span className="text-right font-extrabold tabular-nums max-sm:order-2">{formatCents(o.total_cents)}</span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
