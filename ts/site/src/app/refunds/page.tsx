import type { Metadata } from "next";
import { Container } from "@/components/Container";
import { LegalText } from "@/components/LegalText";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";

export const metadata: Metadata = { title: "Refund policy · LineItem" };

export default function Refunds() {
  return (
    <>
      <SiteHeader />
      <main className="py-16">
        <Container className="flex flex-col gap-6">
          <h1 className="text-display-sm font-bold tracking-tight">Refund policy</h1>
          <LegalText file="refunds.md" />
        </Container>
      </main>
      <SiteFooter />
    </>
  );
}
