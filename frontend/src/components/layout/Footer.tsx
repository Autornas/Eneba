import { Link } from "react-router";
import { BRAND_NAME } from "../../lib/brand";
import { InfoIcon } from "../icons";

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

// Phones: each link is a 44 px tall row (a comfortable tap target); from md the usual tight list.
const linkClass = "flex min-h-11 items-center text-sm text-ink-soft hover:text-ink hover:underline md:inline md:min-h-0 md:text-xs";

export function Footer() {
  return (
    <footer>
      {/* Where Eneba shows the card brands it accepts. We accept none: saying so plainly is more
          honest than a row of logos that suggests real card payments. */}
      <div className="border-t border-accent/30 bg-chip">
        <p className="mx-auto flex max-w-shell items-start gap-2 px-4 py-3 text-xs text-ink-soft">
          <InfoIcon size={16} className="mt-px shrink-0 text-accent" />
          <span>
            <strong className="font-bold text-ink">Demo shop.</strong> {BRAND_NAME}. is an internship project. Checkout uses
            simulated test payments only: no card details, no real money, and the keys are fake. Not affiliated with Eneba.
          </span>
        </p>
      </div>

      <div className="bg-footer">
        <div className="mx-auto max-w-shell px-4 py-10">
          <div className="grid grid-cols-2 gap-8 sm:grid-cols-4">
            {columns.map((c) => (
              <nav key={c.title} aria-label={c.title}>
                <h2 className="mb-3 text-sm font-bold">{c.title}</h2>
                <ul className="md:space-y-2">
                  {c.links.map((l) => (
                    <li key={l.label}>
                      {l.external ? (
                        <a href={l.to} target="_blank" rel="noreferrer" className={linkClass}>
                          {l.label}
                        </a>
                      ) : (
                        <Link to={l.to} className={linkClass}>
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
              © 2026 {BRAND_NAME}. · Internship assignment inspired by eneba.com's design. Not affiliated with Eneba.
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
