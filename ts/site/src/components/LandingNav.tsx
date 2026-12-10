import { SIGN_IN } from "@/lib/links";

const links = [
  { href: "#how", label: "How it works" },
  { href: "#see", label: "Features" },
  { href: "#privacy", label: "Privacy" },
  { href: "/signup", label: "Pricing" },
];

export function LandingNav() {
  return (
    <nav aria-label="Site" className="flex flex-wrap items-center gap-6 text-sm">
      {links.map((l) => (
        <a key={l.href} href={l.href} className="text-on-dark no-underline hover:text-white">
          {l.label}
        </a>
      ))}
      <a href={SIGN_IN} className="inline-flex h-10 items-center rounded-lg border border-ink-line px-4 font-semibold text-white no-underline hover:bg-ink-panel hover:text-white">
        Sign in
      </a>
    </nav>
  );
}
