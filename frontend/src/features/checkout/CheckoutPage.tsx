import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";
import { Link, useNavigate } from "react-router";
import { checkout, type CheckoutLine, type CheckoutOutcome, type PaymentChoice } from "../../api/orders";
import { Button, ButtonLink } from "../../components/ui/Button";
import { cx } from "../../lib/cx";
import { formatCents } from "../../lib/money";
import { loginHref } from "../../lib/safeNext";
import { useCartLines } from "../cart/useCartLines";
import { attemptFingerprint, attemptKey, finishAttempt, sessionStore } from "./idempotency";
import { cartActionsForShortages, shortageText } from "./shortages";
import { useDocumentTitle } from "../../hooks/useDocumentTitle";

// Deliberately NO card fields: this is a public demo, and it must never look like it collects
// real card data (docs/architecture.md "Checkout" explains). The buyer picks the simulated outcome instead.
const PAYMENT_OPTIONS: { value: PaymentChoice; title: string; text: string }[] = [
  { value: "success", title: "Test payment – succeeds", text: "Simulated payment that is approved. You get your keys right away." },
  { value: "decline", title: "Test payment – declined", text: "Simulated payment that the bank declines. Nothing is bought, your cart is kept." },
];

type Notice = { tone: "error" | "info"; lines: string[] };

/** Step 2 of checkout: summary on the right, simulated payment options, "Pay €X". */
export function CheckoutPage() {
  useDocumentTitle("Checkout");
  const { lines, loading, subtotal, keyCount, hasUnavailable, dispatch } = useCartLines();
  const [payment, setPayment] = useState<PaymentChoice>("success");
  const [notice, setNotice] = useState<Notice | null>(null);
  const sending = useRef(false); // blocks a second click in the same tick, before React re-renders
  const navigate = useNavigate();
  const qc = useQueryClient();

  const items: CheckoutLine[] = lines.filter((l) => l.available).map((l) => ({ offer_id: l.item.offerId, quantity: l.item.quantity }));

  const pay = useMutation({
    mutationFn: (key: string) => checkout(items, payment, key),
    onSuccess: (outcome) => handleOutcome(outcome),
    onError: () => {
      // No answer (network error, server error): the attempt stays open, so pressing Pay again
      // re-sends the SAME key and can't create a second order.
      setNotice({ tone: "error", lines: ["We couldn't confirm your payment. Pressing Pay again is safe: you won't be charged twice."] });
    },
    onSettled: () => {
      sending.current = false;
    },
  });

  function handleOutcome(o: CheckoutOutcome) {
    const storage = sessionStore();
    // Stock changed whatever happened: refresh product data (cart lines, product pages).
    void qc.invalidateQueries({ queryKey: ["product"] });
    switch (o.kind) {
      case "fulfilled":
        finishAttempt(storage);
        dispatch({ type: "clear" });
        void qc.invalidateQueries({ queryKey: ["orders"] });
        navigate(`/orders/${o.order.id}`, { state: { justBought: true } });
        return;
      case "pending":
        // A parallel press with the same key is still running: show that order; it updates itself.
        navigate(`/orders/${o.order.id}`);
        return;
      case "declined":
        finishAttempt(storage);
        void qc.invalidateQueries({ queryKey: ["orders"] });
        setNotice({ tone: "error", lines: ["Payment declined. Nothing was charged and your cart is unchanged. You can try again."] });
        return;
      case "short": {
        finishAttempt(storage);
        for (const action of cartActionsForShortages(o.shortages)) dispatch(action);
        const name = (offerId: number) => lines.find((l) => l.item.offerId === offerId)?.product?.name ?? `Offer ${offerId}`;
        setNotice({
          tone: "error",
          lines: [...o.shortages.map((s) => shortageText(s, name(s.offer_id))), "Your cart was updated. Check it and pay again."],
        });
        return;
      }
      case "expired":
        finishAttempt(storage);
        setNotice({ tone: "error", lines: ["This checkout took too long and expired. No keys were delivered. Please pay again."] });
        return;
      case "conflict":
        finishAttempt(storage);
        setNotice({ tone: "error", lines: ["Your cart changed during payment. Please check it and pay again."] });
        return;
      case "unauthorized":
        navigate(loginHref("/checkout"), { replace: true });
        return;
    }
  }

  function onPay() {
    if (sending.current || pay.isPending || items.length === 0) return;
    sending.current = true;
    setNotice(null);
    pay.mutate(attemptKey(sessionStore(), attemptFingerprint(items, payment)));
  }

  if (!loading && lines.length === 0) {
    return (
      <div className="mx-auto flex max-w-shell flex-col items-center gap-4 px-4 py-16 text-center">
        <h1 className="text-section font-bold">Your cart is empty</h1>
        <p className="text-ink-soft">Add a game to your cart first. Your past purchases are in My orders.</p>
        <div className="flex gap-3">
          <ButtonLink to="/store">Browse the store</ButtonLink>
          <ButtonLink to="/orders" variant="outlined">
            My orders
          </ButtonLink>
        </div>
      </div>
    );
  }

  const canPay = !loading && !hasUnavailable && items.length > 0 && !pay.isPending;

  return (
    <div className="mx-auto grid max-w-shell gap-6 px-4 py-8 md:grid-cols-[minmax(0,1fr)_300px]">
      <section aria-labelledby="pay-heading">
        <h1 id="pay-heading" className="mb-3 text-base font-bold">
          Payment method
        </h1>
        <fieldset className="space-y-2" disabled={pay.isPending}>
          <legend className="sr-only">Choose a test payment</legend>
          {PAYMENT_OPTIONS.map((opt) => (
            <label
              key={opt.value}
              className={cx(
                "flex cursor-pointer items-center gap-4 border bg-card p-3 has-focus-visible:outline-2 has-focus-visible:outline-accent",
                payment === opt.value ? "border-accent" : "border-transparent hover:border-ink/30",
              )}
            >
              <span
                className={cx("grid h-12 w-20 shrink-0 place-items-center bg-ink text-xs font-extrabold uppercase", opt.value === "success" ? "text-accent-text" : "text-region-local")}
                aria-hidden
              >
                {opt.value === "success" ? "Test ✓" : "Test ✕"}
              </span>
              <span className="min-w-0 flex-1">
                <span className="block text-sm font-bold">{opt.title}</span>
                <span className="block text-xs text-ink-muted">{opt.text}</span>
              </span>
              <input type="radio" name="payment" value={opt.value} checked={payment === opt.value} onChange={() => setPayment(opt.value)} className="size-5 accent-accent" />
            </label>
          ))}
        </fieldset>
        <p className="mt-3 text-xs text-ink-muted">
          This is a demo shop: no card details are ever asked for, no money moves, and the keys are fake. Never enter real payment data on this site.
        </p>
      </section>

      <aside className="self-start bg-card" aria-labelledby="summary-heading">
        <h2 id="summary-heading" className="sr-only">
          Order summary
        </h2>
        <ul className="space-y-3 p-4" aria-busy={loading}>
          {lines.map(({ item, product, offer, available }) =>
            product ? (
              <li key={item.offerId} className="flex gap-3">
                {product.image_url && <img src={product.image_url} alt="" width={40} height={53} className="h-[53px] w-10 shrink-0 object-cover" />}
                <div className="min-w-0 flex-1 text-xs">
                  <p className="text-ink-soft">
                    Sold by <span className="font-bold text-ink">{offer?.seller.name ?? "—"}</span>
                  </p>
                  <p className="line-clamp-2 font-bold">{product.name}</p>
                  {available && offer ? (
                    <p className="mt-1 flex justify-between font-semibold tabular-nums">
                      <span>× {item.quantity}</span>
                      <span>{formatCents(offer.price_cents * item.quantity)}</span>
                    </p>
                  ) : (
                    <p className="mt-1 font-bold text-region-local">Not available any more</p>
                  )}
                </div>
              </li>
            ) : (
              <li key={item.offerId} className="h-14 animate-pulse bg-raised motion-reduce:animate-none" aria-label="Loading item" />
            ),
          )}
        </ul>
        <div className="space-y-1 border-t border-ink/15 p-4 text-xs font-semibold">
          <p className="flex justify-between">
            <span>
              Subtotal ({keyCount} {keyCount === 1 ? "key" : "keys"})
            </span>
            <span className="tabular-nums">{formatCents(subtotal)}</span>
          </p>
          <p className="flex justify-between text-ink-muted">
            <span>Service fee</span>
            <span>—</span>
          </p>
        </div>
        <div className="border-t border-ink/15 p-4">
          <p className="flex items-baseline justify-between">
            <span className="text-sm font-bold">Total</span>
            <span className="text-2xl font-extrabold tabular-nums">{formatCents(subtotal)}</span>
          </p>

          {notice && (
            <div role="alert" className={cx("mt-3 space-y-1 px-3 py-2 text-xs font-semibold", notice.tone === "error" ? "bg-region-local/20 text-ink" : "bg-raised")}>
              {notice.lines.map((l) => (
                <p key={l}>{l}</p>
              ))}
              {notice.lines.some((l) => l.includes("cart was updated") || l.includes("sold out")) && (
                <Link to="/cart" className="inline-block font-bold text-buy hover:underline">
                  Review cart
                </Link>
              )}
            </div>
          )}
          {hasUnavailable && (
            <p role="alert" className="mt-3 text-xs font-semibold text-region-local">
              Some items are not available any more. <Link to="/cart" className="text-buy underline">Remove them in your cart</Link> to pay.
            </p>
          )}

          <Button onClick={onPay} disabled={!canPay} aria-busy={pay.isPending} className="mt-4 h-11 w-full">
            {pay.isPending ? "Paying…" : `Pay ${formatCents(subtotal)}`}
          </Button>
          <p className="mt-2 text-micro text-ink-muted">The server recalculates the price and reserves your keys when you pay.</p>
        </div>
      </aside>
    </div>
  );
}
