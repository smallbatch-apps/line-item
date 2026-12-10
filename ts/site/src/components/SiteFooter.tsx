import { Container } from "./Container";

const footerLinks = [
  { href: "/signup", label: "Pricing" },
  { href: "/privacy", label: "Privacy" },
  { href: "/terms", label: "Terms" },
  { href: "/refunds", label: "Refunds" },
];

export function SiteFooter() {
  return (
    <footer className="border-t border-line">
      <Container className="flex flex-wrap justify-between gap-4 py-7 text-fine text-muted">
        <span>LineItem</span>
        <span className="flex gap-4">
          {footerLinks.map((l) => (
            <a key={l.href} href={l.href} className="text-muted hover:text-ink">
              {l.label}
            </a>
          ))}
        </span>
        <span>Claude Code · Jira</span>
      </Container>
    </footer>
  );
}
