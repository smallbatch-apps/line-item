import { Container } from "./Container";

const faq = [
  {
    q: "What happens when the trial ends?",
    a: "Choose a plan to keep going. Until you do, usage stops uploading but isn’t lost: it waits on each person’s machine and arrives as soon as you subscribe.",
  },
  { q: "Which agents and trackers work?", a: "Claude Code and Jira today, with Codex, Gemini CLI and Linear next." },
  { q: "Does LineItem see our code?", a: "No. Only usage amounts, the type of work and the ticket key are sent. Prompts, code and commands stay on the developer’s machine." },
];

export function Faq() {
  return (
    <section className="border-t border-line bg-surface py-18">
      <Container className="flex flex-col gap-8">
        <h2 className="text-subhead font-bold tracking-tight">Questions</h2>
        <div className="grid gap-x-12 gap-y-7 md:grid-cols-2">
          {faq.map((f) => (
            <div key={f.q} className="flex flex-col gap-2">
              <h3 className="text-lg font-semibold">{f.q}</h3>
              <p className="text-body leading-relaxed text-muted">{f.a}</p>
            </div>
          ))}
        </div>
      </Container>
    </section>
  );
}
