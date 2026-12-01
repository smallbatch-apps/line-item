// A Font Awesome icon from the shared Kit. Decorative unless given a label.
export function Icon({ name, family = "fa-solid", className = "" }: { name: string; family?: string; className?: string }) {
  return <i className={`${family} fa-${name} ${className}`} aria-hidden="true" />;
}
