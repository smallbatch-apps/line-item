import { ButtonLink } from "./ButtonLink";
import { Container } from "./Container";

export function ClosingBanner() {
  return (
    <section className="pb-24">
      <Container>
        <div className="flex flex-wrap items-center justify-between gap-6 rounded-banner bg-accent px-12 py-14 text-white">
          <div className="flex max-w-155 flex-col gap-2.5">
            <h2 className="text-stat font-bold tracking-tight">See what your next ticket costs.</h2>
            <p className="text-lg leading-relaxed text-accent-soft">Create an org, invite your team, connect your tracker. Costs show up on the next ticket that moves.</p>
          </div>
          <ButtonLink href="/signup" variant="light" large>
            Get started
          </ButtonLink>
        </div>
      </Container>
    </section>
  );
}
