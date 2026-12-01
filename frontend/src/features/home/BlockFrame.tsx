import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { getBlock, type HomeBlock } from "../../api/home";
import { Button, ButtonLink } from "../../components/ui/Button";
import { SectionHeading } from "../../components/ui/SectionHeading";
import { cx } from "../../lib/cx";
import { safeNext } from "../../lib/safeNext";

type Props<T> = {
  block: HomeBlock;
  band: boolean;
  /** Same size as the loaded block, so the page doesn't jump when the data arrives. */
  skeleton: ReactNode;
  /** True -> render nothing (e.g. no running deals): an empty section is noise. */
  isEmpty?: (data: T) => boolean;
  /** Less vertical padding (banners, shortcuts). */
  compact?: boolean;
  children: (data: T) => ReactNode;
};

export const blockQueryKey = (block: HomeBlock) => ["home-block", block.id, block.endpoint] as const;

/**
 * The shell every block shares: fetches the block's OWN endpoint, then shows its skeleton, its
 * error with a retry, or its content, plus the title and the "Show all" link from the layout.
 * A failing endpoint only affects this one section.
 */
export function BlockFrame<T>({ block, band, skeleton, isEmpty, compact, children }: Props<T>) {
  const q = useQuery({
    queryKey: blockQueryKey(block),
    queryFn: () => getBlock<T>(block.endpoint),
    retry: 1, // one quiet retry (a cold API), then show the error with its own button
  });

  if (q.isSuccess && isEmpty?.(q.data)) return null;

  const headingId = `home-${block.id}`;
  const title = block.title.trim();

  return (
    <section
      aria-labelledby={title ? headingId : undefined}
      aria-label={title ? undefined : block.id.replace(/-/g, " ")}
      className={cx(band && "bg-band")}
    >
      <div className={cx("mx-auto max-w-shell px-4", compact ? "py-4" : "py-8 md:py-10")}>
        {title && <SectionHeading id={headingId}>{title}</SectionHeading>}
        {q.isPending ? (
          <div role="status" aria-label={`Loading ${title || "section"}`}>
            {skeleton}
          </div>
        ) : q.isError ? (
          <BlockError title={title} message={q.error.message} onRetry={() => void q.refetch()} retrying={q.isFetching} />
        ) : (
          <>
            {children(q.data)}
            {block.show_all && (
              <div className="mt-8 flex justify-center">
                <ButtonLink to={safeNext(block.show_all)} variant="outlined">
                  Show all
                </ButtonLink>
              </div>
            )}
          </>
        )}
      </div>
    </section>
  );
}

export function BlockError({
  title,
  message,
  onRetry,
  retrying = false,
}: {
  title: string;
  message: string;
  onRetry: () => void;
  retrying?: boolean;
}) {
  return (
    <div role="alert" className="flex flex-col items-center gap-3 bg-card px-4 py-8 text-center">
      <p className="font-bold">Couldn't load {title ? `"${title}"` : "this section"}.</p>
      <p className="text-sm text-ink-muted">{message}. The rest of the page still works; try this part again.</p>
      <Button variant="outlined" onClick={onRetry} disabled={retrying}>
        {retrying ? "Retrying…" : "Try again"}
      </Button>
    </div>
  );
}
