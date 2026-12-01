// A Font Awesome icon from the project's Kit. Decorative by default; pass a
// label when the icon is the only content of a control.
export function Icon({ name, family = "fa-solid", label, className = "" }: { name: string; family?: string; label?: string; className?: string }) {
  return <i className={`${family} fa-${name} ${className}`} aria-hidden={label ? undefined : true} aria-label={label} role={label ? "img" : undefined} />;
}
