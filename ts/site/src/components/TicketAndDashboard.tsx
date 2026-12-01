import { Container } from "./Container";
import { FeatureCard } from "./FeatureCard";
import { SectionIntro } from "./SectionIntro";

export function TicketAndDashboard() {
  return (
    <section id="see" className="border-y border-line bg-surface py-24">
      <Container className="flex flex-col gap-11">
        <SectionIntro title="On the ticket, and in the dashboard">
          See and track costs on the ticket directly, or open the dashboard for the details and the places you could be spending less.
        </SectionIntro>
        <div className="flex flex-wrap gap-6">
          <FeatureCard
            kicker="On the ticket"
            kickerClass="text-tracker-ink"
            title="Cost lives with the work"
            items={["The running total on every ticket, updated as it moves", "What it went on: building, testing, research or review", "A history that shows what rework and QA bounces cost"]}
          />
          <FeatureCard
            kicker="In the dashboard"
            kickerClass="text-accent-strong"
            title="Details and savings"
            items={["Spend across the team, by ticket, epic and period", "Optimization opportunities, like tickets where testing or research is eating the budget", "Unassigned spend, so no AI work goes unaccounted for"]}
          />
        </div>
      </Container>
    </section>
  );
}
