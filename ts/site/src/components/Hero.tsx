import { ButtonLink } from "./ButtonLink";
import { Container } from "./Container";
import { RotatingHeadline } from "./RotatingHeadline";
import { SampleCost } from "./SampleCost";

export function Hero() {
  return (
    <section className="bg-ink pt-18 pb-24 text-page">
      <Container className="flex flex-wrap items-center gap-14">
        <div className="flex min-w-0 grow basis-115 flex-col gap-6">
          <span className="num text-fine text-accent-on-dark">For teams coding with AI agents</span>
          <RotatingHeadline />
          <p className="max-w-135 text-lead leading-relaxed text-on-dark">
            Know what every feature costs to build with AI. LineItem puts the cost on the ticket automatically and shows where the money goes, so you can plan, report and spend less.
          </p>
          <div className="flex flex-wrap gap-3">
            <ButtonLink href="/signup">Get started</ButtonLink>
            <ButtonLink href="#how" variant="outline-dark">
              See how it works
            </ButtonLink>
          </div>
          <p className="text-sm text-fine-print">Set up in minutes. Nothing changes in how your team works.</p>
        </div>
        <SampleCost />
      </Container>
    </section>
  );
}
