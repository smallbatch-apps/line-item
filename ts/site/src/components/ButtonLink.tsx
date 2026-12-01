import type { AnchorHTMLAttributes } from "react";

type Variant = "primary" | "outline-dark" | "light";

const variants: Record<Variant, string> = {
  primary: "bg-accent text-white hover:bg-accent-strong hover:text-white",
  "outline-dark": "border border-ink-line text-white hover:bg-ink-panel hover:text-white",
  light: "bg-white text-accent-strong hover:bg-accent-tint hover:text-accent-strong",
};

type Props = AnchorHTMLAttributes<HTMLAnchorElement> & { variant?: Variant; large?: boolean };

export function ButtonLink({ variant = "primary", large = false, className = "", ...props }: Props) {
  const size = large ? "h-13 px-6.5 text-base" : "h-12 px-5.5 text-body";
  return <a className={`inline-flex items-center justify-center gap-2.5 rounded-button font-semibold no-underline ${size} ${variants[variant]} ${className}`} {...props} />;
}
