import type { CSSProperties } from "react";
import { Link } from "react-router";
import type { Banner, BannersData } from "../../../api/home";
import { cx } from "../../../lib/cx";
import { safeNext } from "../../../lib/safeNext";
import { BlockFrame } from "../BlockFrame";
import { safeColor } from "../homeText";
import type { BlockProps } from "../registry";

/** Hero banner + three side banners, like the reference's top row. */
export function BannersBlock({ block, band }: BlockProps) {
  return (
    <BlockFrame<BannersData>
      block={block}
      band={band}
      compact
      skeleton={<BannersSkeleton />}
      isEmpty={(d) => !d.hero && d.side.length === 0}
    >
      {(d) => (
        <div className="grid grid-cols-3 gap-2 lg:grid-cols-[minmax(0,2.6fr)_repeat(3,minmax(0,1fr))]">
          {d.hero && <HeroBanner banner={d.hero} />}
          {/* Phones: the side banners swipe (too narrow for three titles side by side).
              sm: a 3-column row. lg: `contents` makes them columns of the outer grid. */}
          {d.side.length > 0 && (
            <div className="scrollbar-none col-span-3 flex snap-x gap-2 overflow-x-auto sm:grid sm:grid-cols-3 sm:overflow-visible lg:contents">
              {d.side.map((b) => (
                <SideBanner key={b.id} banner={b} />
              ))}
            </div>
          )}
        </div>
      )}
    </BlockFrame>
  );
}

const gradient = (b: Banner): CSSProperties => ({
  backgroundImage: `linear-gradient(135deg, ${safeColor(b.color_from, "#4618ac")}, ${safeColor(b.color_to, "#1f0a4d")})`,
});

/** Our own artwork: concentric rings in the banner's accent colour. No third-party images. */
function Rings({ color, className }: { color: string; className?: string }) {
  return (
    <svg viewBox="0 0 200 200" aria-hidden="true" className={cx("pointer-events-none absolute", className)}>
      {[30, 55, 80, 105, 130].map((r) => (
        <circle key={r} cx="100" cy="100" r={r} fill="none" stroke={color} strokeOpacity={0.18} strokeWidth={10} />
      ))}
    </svg>
  );
}

function HeroBanner({ banner: b }: { banner: Banner }) {
  const accent = safeColor(b.accent, "#84e916");
  const [left, mid, right] = b.image_urls;
  return (
    <Link
      to={safeNext(b.href)}
      style={gradient(b)}
      className="group relative col-span-3 flex h-56 overflow-hidden md:h-64 lg:col-span-1"
    >
      <Rings color={accent} className="-right-16 -bottom-24 h-96 w-96" />
      <div className="relative z-10 flex max-w-[58%] flex-col justify-center gap-2 p-5 md:p-7">
        <h2 className="text-3xl leading-none font-extrabold tracking-tight uppercase md:text-[2.75rem]" style={{ color: accent }}>
          {b.title}
        </h2>
        <p className="text-sm font-bold md:text-base">{b.subtitle}</p>
        <span
          className="mt-2 w-fit rounded-control px-5 py-2 text-sm font-extrabold text-card uppercase transition-[filter] group-hover:brightness-110"
          style={{ backgroundColor: accent }}
        >
          {b.cta_text}
        </span>
      </div>
      {/* Three generated covers fanned out on the right, like box art on the reference. */}
      <div aria-hidden="true" className="absolute top-1/2 right-3 h-[62%] w-[38%] -translate-y-1/2 md:right-6">
        {right && <Cover src={right} className="right-0 hidden rotate-6 sm:block" />}
        {left && <Cover src={left} className="right-[40%] hidden -rotate-6 sm:block" />}
        {mid && <Cover src={mid} className="right-2 z-10 scale-110 sm:right-[20%]" />}
      </div>
    </Link>
  );
}

function Cover({ src, className }: { src: string; className?: string }) {
  return (
    <img
      src={src}
      alt=""
      width={150}
      height={200}
      decoding="async"
      className={cx(
        "absolute top-0 aspect-[3/4] h-full w-auto shadow-2xl ring-1 ring-black/30 transition-transform duration-300 group-hover:-translate-y-1 motion-reduce:transition-none",
        className,
      )}
    />
  );
}

function SideBanner({ banner: b }: { banner: Banner }) {
  const accent = safeColor(b.accent, "#ffffff");
  const image = b.image_urls[0];
  return (
    <Link
      to={safeNext(b.href)}
      style={gradient(b)}
      className="group relative flex h-40 w-[46%] shrink-0 snap-start flex-col overflow-hidden p-3 sm:w-auto md:h-64 md:p-4"
    >
      <Rings color={accent} className="-top-20 -left-20 h-56 w-56" />
      <div className="relative z-10">
        <h3 className="text-base leading-tight font-extrabold uppercase sm:text-lg md:text-xl lg:text-lg" style={{ color: accent }}>
          {b.title}
        </h3>
        <p className="mt-1 hidden text-xs font-bold text-ink-soft sm:block">{b.subtitle}</p>
      </div>
      {image && (
        <img
          src={image}
          alt=""
          aria-hidden="true"
          width={120}
          height={160}
          decoding="async"
          className="absolute right-2 bottom-8 aspect-[3/4] h-16 w-auto rotate-6 shadow-xl ring-1 ring-black/30 transition-transform duration-300 group-hover:rotate-3 motion-reduce:transition-none sm:h-20 md:right-auto md:bottom-12 md:left-1/2 md:h-28 md:-translate-x-1/2"
        />
      )}
      <span className="relative z-10 mt-auto w-fit text-[0.6875rem] font-extrabold uppercase underline decoration-2 underline-offset-4 sm:text-xs">
        {b.cta_text}
      </span>
    </Link>
  );
}

function BannersSkeleton() {
  return (
    <div
      aria-hidden="true"
      className="grid animate-pulse grid-cols-3 gap-2 motion-reduce:animate-none lg:grid-cols-[minmax(0,2.6fr)_repeat(3,minmax(0,1fr))]"
    >
      <div className="col-span-3 h-56 bg-card md:h-64 lg:col-span-1" />
      {[0, 1, 2].map((i) => (
        <div key={i} className="h-40 bg-card md:h-64" />
      ))}
    </div>
  );
}
