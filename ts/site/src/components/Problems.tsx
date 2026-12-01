import { Container } from "./Container";

const problems = [
  { q: "What did that feature cost?", a: "AI spend arrives as one bill at the end of the month. LineItem breaks it down to the ticket, so you know what each piece of work cost." },
  { q: "Where is the money going?", a: "See whether spend goes on building, testing or research, and catch the tickets that cost far more than they should." },
  { q: "What will the next one cost?", a: "Estimate and budget new work from what similar tickets actually cost, not from guesses." },
];

export function Problems() {
  return (
    <section className="pt-24">
      <Container className="grid gap-10 md:grid-cols-3">
        {problems.map((p) => (
          <div key={p.q} className="flex flex-col gap-2.5">
            <h2 className="text-card font-bold tracking-tight">{p.q}</h2>
            <p className="leading-relaxed text-muted">{p.a}</p>
          </div>
        ))}
      </Container>
    </section>
  );
}
