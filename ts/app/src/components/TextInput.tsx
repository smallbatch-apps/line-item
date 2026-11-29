import type { InputHTMLAttributes } from "react";

export function TextInput({ className = "", ...props }: InputHTMLAttributes<HTMLInputElement>) {
  return <input className={`h-11 rounded-lg border border-line-input bg-surface px-3.5 text-ink placeholder:text-faint ${className}`} {...props} />;
}
