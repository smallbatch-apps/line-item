import { Container } from "./Container";

export function SiteFooter() {
  return (
    <footer className="border-t border-line">
      <Container className="flex flex-wrap justify-between gap-4 py-7 text-fine text-muted">
        <span>LineItem</span>
        <span>Claude Code · Jira</span>
      </Container>
    </footer>
  );
}
