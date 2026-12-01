import { ClosingBanner } from "@/components/ClosingBanner";
import { Hero } from "@/components/Hero";
import { HowItWorks } from "@/components/HowItWorks";
import { LandingNav } from "@/components/LandingNav";
import { Privacy } from "@/components/Privacy";
import { Problems } from "@/components/Problems";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";
import { TicketAndDashboard } from "@/components/TicketAndDashboard";
import { WorksWith } from "@/components/WorksWith";

export default function Landing() {
  return (
    <>
      <SiteHeader>
        <LandingNav />
      </SiteHeader>
      <main>
        <Hero />
        <WorksWith />
        <Problems />
        <HowItWorks />
        <TicketAndDashboard />
        <Privacy />
        <ClosingBanner />
      </main>
      <SiteFooter />
    </>
  );
}
