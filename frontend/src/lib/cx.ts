/** Joins class names, skipping false/undefined: cx("a", cond && "b"). */
export const cx = (...classes: (string | false | null | undefined)[]) => classes.filter(Boolean).join(" ");
