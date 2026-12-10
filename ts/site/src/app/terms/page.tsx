import type { Metadata } from "next";
import { Container } from "@/components/Container";
import { LegalText } from "@/components/LegalText";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";

export const metadata: Metadata = { title: "Terms and conditions · LineItem" };

export default function Terms() {
  return (
    <>
      <SiteHeader />
      <main className="py-16">
        <Container className="flex flex-col gap-6">
          <h1 className="text-display-sm font-bold tracking-tight">Terms and conditions</h1>
          <LegalText file="terms.md" />
        </Container>
      </main>
      <SiteFooter />
    </>
  );
}
