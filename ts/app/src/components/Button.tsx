import type { ButtonHTMLAttributes } from "react";

export type Variant = "primary" | "dark" | "secondary" | "danger";
type Size = "md" | "sm";

const variants: Record<Variant, string> = {
  primary: "bg-accent text-white hover:bg-accent-strong",
  dark: "bg-ink text-white hover:bg-ink-2",
  secondary: "border border-line-input bg-surface text-ink hover:bg-hover",
  danger: "border border-danger-line bg-surface text-danger-ink hover:bg-warn-tint",
};

const sizes: Record<Size, string> = {
  md: "h-11 px-4 text-sm font-semibold",
  sm: "h-9 px-3 text-caption font-medium",
};

// buttonClasses lets links that act as buttons share the same look.
export function buttonClasses(variant: Variant = "primary", size: Size = "md") {
  return `inline-flex items-center justify-center gap-2 rounded-lg no-underline disabled:opacity-50 ${variants[variant]} ${sizes[size]}`;
}

type Props = ButtonHTMLAttributes<HTMLButtonElement> & { variant?: Variant; size?: Size };

export function Button({ variant = "primary", size = "md", className = "", ...props }: Props) {
  return <button className={`${buttonClasses(variant, size)} cursor-pointer ${className}`} {...props} />;
}
