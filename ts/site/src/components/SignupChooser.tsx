"use client";

import { useState, type ReactNode } from "react";
import { plans, type PlanId } from "@/lib/plans";
import { AccountPanel } from "./AccountPanel";
import { Container } from "./Container";
import { PlanCard } from "./PlanCard";

// The plan cards and account panel share the chosen plan, which the sign-up
// links carry into the app.
export function SignupChooser({ intro, gettingStarted }: { intro: ReactNode; gettingStarted: ReactNode }) {
  const [plan, setPlan] = useState<PlanId>("small");
  const chosen = plans.find((p) => p.id === plan)!;
  return (
    <>
      <section className="pt-16 pb-10">
        <Container className="flex flex-col items-center gap-3 text-center">{intro}</Container>
      </section>
      <section className="pb-16">
        <Container className="grid items-stretch gap-5 md:grid-cols-2">
          {plans.map((p) => (
            <PlanCard key={p.id} plan={p} selected={p.id === plan} onSelect={() => setPlan(p.id)} />
          ))}
        </Container>
      </section>
      <section id="account" className="pb-20">
        <Container className="flex flex-wrap gap-6">
          <AccountPanel plan={plan} planName={chosen.name} />
          {gettingStarted}
        </Container>
      </section>
    </>
  );
}
