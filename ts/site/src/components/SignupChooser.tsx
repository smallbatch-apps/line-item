"use client";

import { useState, type ReactNode } from "react";
import { plans, type Billing, type PlanId } from "@/lib/plans";
import { AccountPanel } from "./AccountPanel";
import { BillingToggle } from "./BillingToggle";
import { Container } from "./Container";
import { PlanCard } from "./PlanCard";

// The billing toggle, plan cards and account panel share the chosen plan
// and billing period, which the sign-up links carry into the app.
export function SignupChooser({ intro, gettingStarted }: { intro: ReactNode; gettingStarted: ReactNode }) {
  const [plan, setPlan] = useState<PlanId>("team");
  const [billing, setBilling] = useState<Billing>("monthly");
  const chosen = plans.find((p) => p.id === plan)!;
  return (
    <>
      <section className="pt-16 pb-10">
        <Container className="flex flex-col items-center gap-3 text-center">
          {intro}
          <div className="mt-3">
            <BillingToggle value={billing} onChange={setBilling} />
          </div>
        </Container>
      </section>
      <section className="pb-16">
        <Container className="grid items-stretch gap-5 md:grid-cols-3">
          {plans.map((p) => (
            <PlanCard key={p.id} plan={p} billing={billing} selected={p.id === plan} onSelect={() => setPlan(p.id)} />
          ))}
        </Container>
      </section>
      <section id="account" className="pb-20">
        <Container className="flex flex-wrap gap-6">
          <AccountPanel plan={plan} planName={chosen.name} billing={billing} />
          {gettingStarted}
        </Container>
      </section>
    </>
  );
}
