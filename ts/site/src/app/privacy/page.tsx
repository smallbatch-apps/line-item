import type { Metadata } from "next";
import { Container } from "@/components/Container";
import { LegalText } from "@/components/LegalText";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";

export const metadata: Metadata = { title: "Privacy policy · LineItem" };

export default function PrivacyPolicy() {
  return (
    <>
      <SiteHeader />
      <main className="py-16">
        <Container className="flex flex-col gap-6">
          <h1 className="text-display-sm font-bold tracking-tight">Privacy policy</h1>
          <LegalText file="privacy.md" />
        </Container>
      </main>
      <SiteFooter />
    </>
  );
}
