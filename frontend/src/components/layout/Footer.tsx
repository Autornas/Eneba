import { Link } from "react-router";
import { BRAND_NAME } from "../../lib/brand";

const REPO_URL = "https://github.com/Autornas/Eneba";

const columns: { title: string; links: { label: string; to: string; external?: boolean }[] }[] = [
  {
    title: "Shop",
    links: [
      { label: "Games", to: "/store?kind=game" },
      { label: "DLC", to: "/store?kind=dlc" },
      { label: "Gift cards", to: "/store?kind=gift_card" },
      { label: "Subscriptions", to: "/store?kind=subscription" },
    ],
  },
  {
    title: "Platforms",
    links: [
      { label: "Steam", to: "/store?platform=steam" },
      { label: "PlayStation", to: "/store?platform=playstation" },
      { label: "Xbox", to: "/store?platform=xbox" },
      { label: "Nintendo", to: "/store?platform=nintendo" },
    ],
  },
  {
    title: "Deals",
    links: [
      { label: "Biggest discounts", to: "/store?sort=discount" },
      { label: "Cheapest first", to: "/store?sort=price_asc" },
      { label: "New releases", to: "/store?sort=newest" },
    ],
  },
  {
    title: "About",
    links: [
      { label: "Source code", to: REPO_URL, external: true },
      { label: "API status", to: "/status" },
    ],
  },
];

// Text marks instead of logo images: no third-party trademark artwork.
const paymentMethods = ["VISA", "Mastercard", "PayPal", "Apple Pay", "Google Pay", "Crypto"];

export function Footer() {
  return (
    <footer>
      <div className="bg-white">
        <ul aria-label="Payment methods" className="mx-auto flex max-w-shell flex-wrap items-center gap-x-6 gap-y-1 px-4 py-2.5">
          {paymentMethods.map((m) => (
            <li key={m} className="text-xs font-extrabold tracking-tight text-card/80 italic">
              {m}
            </li>
          ))}
        </ul>
      </div>

      <div className="bg-footer">
        <div className="mx-auto max-w-shell px-4 py-10">
          <div className="grid grid-cols-2 gap-8 sm:grid-cols-4">
            {columns.map((c) => (
              <nav key={c.title} aria-label={c.title}>
                <h2 className="mb-3 text-sm font-bold">{c.title}</h2>
                <ul className="space-y-2">
                  {c.links.map((l) => (
                    <li key={l.label}>
                      {l.external ? (
                        <a href={l.to} target="_blank" rel="noreferrer" className="text-xs text-ink-soft hover:text-ink hover:underline">
                          {l.label}
                        </a>
                      ) : (
                        <Link to={l.to} className="text-xs text-ink-soft hover:text-ink hover:underline">
                          {l.label}
                        </Link>
                      )}
                    </li>
                  ))}
                </ul>
              </nav>
            ))}
          </div>

          <div className="mt-10 flex flex-col gap-4 border-t border-ink/10 pt-6 sm:flex-row sm:items-center sm:justify-between">
            <p className="text-xs text-ink-muted">
              © 2026 {BRAND_NAME} · Internship assignment demo inspired by eneba.com. Not affiliated with Eneba. No
              real purchases; all keys are fake.
            </p>
            <span className="self-start rounded-control border border-ink px-3 py-1.5 text-xs font-bold whitespace-nowrap sm:self-auto">
              English <span className="px-1 text-ink-muted">|</span> EUR
            </span>
          </div>
        </div>
      </div>
    </footer>
  );
}
