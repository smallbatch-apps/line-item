import { Container } from "./Container";

const shipped = "rounded-full px-3 py-1.5 font-semibold";
const next = "rounded-full border border-dashed border-line-input px-3 py-1.5 text-muted";

export function WorksWith() {
  return (
    <section aria-label="Works with" className="border-b border-line bg-surface">
      <Container className="flex flex-wrap items-center gap-x-12 gap-y-4 py-6 text-sm">
        <div className="flex flex-wrap items-center gap-2.5">
          <span className="font-medium text-muted">Agents</span>
          <span className={`${shipped} bg-accent-tint text-accent-strong`}>Claude Code</span>
          <span className={next}>Codex · next</span>
          <span className={next}>Gemini CLI · next</span>
        </div>
        <div className="flex flex-wrap items-center gap-2.5">
          <span className="font-medium text-muted">Trackers</span>
          <span className={`${shipped} bg-tracker-tint text-tracker-ink`}>Jira</span>
          <span className={next}>Linear · next</span>
        </div>
      </Container>
    </section>
  );
}
