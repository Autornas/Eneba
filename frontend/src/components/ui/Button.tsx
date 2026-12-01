import type { ButtonHTMLAttributes } from "react";
import { Link, type LinkProps } from "react-router";
import { cx } from "../../lib/cx";

type Variant = "filled" | "outlined";

// filled: yellow "Buy" button. outlined: Eneba's thin white "Show all" box.
const variants: Record<Variant, string> = {
  filled: "bg-buy text-card hover:brightness-95",
  outlined: "border border-ink text-ink hover:bg-ink/10",
};

export const buttonClass = (variant: Variant = "filled", className?: string) =>
  cx(
    // min-h-11: 44 px tap target on phones; desktop keeps Eneba's slimmer buttons.
    "inline-flex min-h-11 items-center justify-center gap-2 rounded-control px-6 py-1.5 text-sm font-bold md:min-h-0",
    "transition-colors disabled:cursor-not-allowed disabled:opacity-60",
    variants[variant],
    className,
  );

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & { variant?: Variant };

export function Button({ variant, className, type = "button", ...rest }: ButtonProps) {
  return <button type={type} className={buttonClass(variant, className)} {...rest} />;
}

/** A router link that looks like a button ("Show all"). */
export function ButtonLink({ variant, className, ...rest }: LinkProps & { variant?: Variant }) {
  return <Link className={buttonClass(variant, className)} {...rest} />;
}
