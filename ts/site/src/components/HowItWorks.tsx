import { Container } from "./Container";
import { SectionIntro } from "./SectionIntro";
import { StepBadge } from "./StepBadge";

const steps = [
  { title: "Connect your tracker", body: "An admin creates your org and connects Jira. A Jira admin approves the connection once." },
  { title: "Add your team", body: "Send an invite link. Each developer installs a small plugin and signs in once." },
  { title: "Work as usual", body: "Costs follow the branch to the ticket and appear every time it changes status." },
];

export function HowItWorks() {
  return (
    <section id="how" className="py-24">
      <Container className="flex flex-col gap-11">
        <SectionIntro title="Up and running in minutes">No timesheets, no tagging, no change to how anyone works. Set it up once and the costs follow the work.</SectionIntro>
        <div className="grid gap-5 md:grid-cols-3">
          {steps.map((s, i) => (
            <div key={s.title} className="flex flex-col gap-3.5 rounded-panel border border-line bg-surface p-7">
              <div className="flex items-center gap-3">
                <StepBadge n={i + 1} />
                <h3 className="text-lead font-semibold">{s.title}</h3>
              </div>
              <p className="text-body leading-relaxed text-muted">{s.body}</p>
            </div>
          ))}
        </div>
      </Container>
    </section>
  );
}
