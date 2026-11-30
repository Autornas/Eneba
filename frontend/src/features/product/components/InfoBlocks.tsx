import type { ReactNode } from "react";
import type { ProductDetail } from "../../../api/catalog";
import { CheckCircleIcon, KeyIcon, PlatformIcon, WarningIcon } from "../../../components/icons";
import { activationHint } from "../productText";

function Block({ icon, title, children, tone = "default" }: { icon: ReactNode; title: string; children: ReactNode; tone?: "default" | "warn" }) {
  return (
    <li className="flex gap-3">
      <span className={tone === "warn" ? "mt-0.5 shrink-0 text-region-local" : "mt-0.5 shrink-0 text-accent-text"}>{icon}</span>
      <div>
        <p className="text-sm font-bold">{title}</p>
        <p className="text-xs text-ink-soft">{children}</p>
      </div>
    </li>
  );
}

/** The 2×2 facts under the title, like Eneba's region / activation / delivery blocks. */
export function InfoBlocks({ product }: { product: ProductDetail }) {
  const global = product.region.slug === "global";
  return (
    <ul className="grid gap-4 sm:grid-cols-2">
      {global ? (
        <Block icon={<CheckCircleIcon size={26} />} title="GLOBAL">
          Can be activated in any country.
        </Block>
      ) : (
        <Block icon={<WarningIcon size={26} />} title={`${product.region.name} only`} tone="warn">
          Region-locked: check that your account&apos;s country is in this region before buying.
        </Block>
      )}
      {product.kind === "gift_card" || product.kind === "subscription" ? (
        <Block icon={<PlatformIcon slug={product.platform.slug} size={26} />} title={`Redeem on ${product.platform.name}`}>
          {product.kind === "gift_card"
            ? `Adds the credit to your ${product.platform.name} account wallet.`
            : `Adds the membership to your ${product.platform.name} account.`}
        </Block>
      ) : (
        <Block icon={<PlatformIcon slug={product.platform.slug} size={26} />} title={`Activate on ${product.platform.name}`}>
          {activationHint(product.platform.slug)}
        </Block>
      )}
      <Block icon={<KeyIcon size={26} />} title="Digital key">
        Delivered instantly after payment. No shipping.
      </Block>
      {product.release_date && (
        <Block icon={<CheckCircleIcon size={26} />} title="Released">
          {new Date(`${product.release_date}T00:00:00Z`).toLocaleDateString("en-GB", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" })}
        </Block>
      )}
    </ul>
  );
}
