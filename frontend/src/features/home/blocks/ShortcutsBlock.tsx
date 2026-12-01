import { Link } from "react-router";
import type { ShortcutsData } from "../../../api/home";
import { ShortcutIcon } from "../../../components/icons";
import { safeNext } from "../../../lib/safeNext";
import { BlockFrame } from "../BlockFrame";
import { ScrollRow } from "../components/ScrollRow";
import type { BlockProps } from "../registry";

/** The icon row under the banners: each one opens the store with a filter applied. */
export function ShortcutsBlock({ block, band }: BlockProps) {
  return (
    <BlockFrame<ShortcutsData>
      block={block}
      band={band}
      compact
      skeleton={<ShortcutsSkeleton />}
      isEmpty={(d) => d.items.length === 0}
    >
      {(d) => (
        <ScrollRow label="Shortcuts" className="gap-1 snap-none">
          {d.items.map((s) => (
            // flex-1 + a min width: the icons spread across the row on desktop and scroll on phones.
            <li key={s.id} className="min-w-[5.25rem] flex-1 shrink-0">
              <Link
                to={safeNext(s.href)}
                className="flex flex-col items-center gap-1.5 rounded-control px-1 py-2 text-center text-meta font-bold text-ink-soft transition-colors hover:bg-ink/10 hover:text-ink"
              >
                <ShortcutIcon name={s.icon} size={24} />
                {s.label}
              </Link>
            </li>
          ))}
        </ScrollRow>
      )}
    </BlockFrame>
  );
}

function ShortcutsSkeleton() {
  return (
    <div aria-hidden="true" className="flex animate-pulse gap-1 overflow-hidden motion-reduce:animate-none">
      {Array.from({ length: 11 }, (_, i) => (
        <div key={i} className="flex min-w-[5.25rem] flex-1 flex-col items-center gap-1.5 py-2">
          <div className="h-6 w-6 rounded-control bg-card" />
          <div className="h-2.5 w-12 rounded-control bg-card" />
        </div>
      ))}
    </div>
  );
}
