import { Container } from "./Container";

export function Privacy() {
  return (
    <section id="privacy" className="py-24">
      <Container className="flex flex-wrap gap-12">
        <div className="flex min-w-0 grow basis-90 flex-col gap-3.5">
          <h2 className="text-section font-bold tracking-tight">Your code stays yours</h2>
          <p className="text-lg leading-relaxed text-muted">LineItem only needs usage numbers to work out cost. Prompts, code and commands never leave the developer&apos;s machine.</p>
        </div>
        <div className="grid min-w-0 grow basis-120 grid-cols-2 gap-4">
          <div className="flex flex-col gap-2.5 rounded-xl bg-ok-tint p-5.5 text-ok-ink">
            <h3 className="text-body font-semibold">Shared with LineItem</h3>
            <ul className="list-disc pl-4.5 text-sm leading-loose">
              <li>Usage amounts</li>
              <li>Type of work</li>
              <li>Ticket key</li>
              <li>Ticket title, if Jira is connected</li>
              <li>Timestamps</li>
            </ul>
          </div>
          <div className="flex flex-col gap-2.5 rounded-xl border border-line bg-surface p-5.5 text-ink-2">
            <h3 className="text-body font-semibold">Never shared</h3>
            <ul className="list-disc pl-4.5 text-sm leading-loose">
              <li>Prompts</li>
              <li>Code</li>
              <li>Commands</li>
              <li>Ticket descriptions</li>
            </ul>
          </div>
        </div>
      </Container>
    </section>
  );
}
