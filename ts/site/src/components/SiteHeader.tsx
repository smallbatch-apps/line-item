import Link from "next/link";
import type { ReactNode } from "react";
import { Container } from "./Container";
import { Logo } from "./Logo";

export function SiteHeader({ children }: { children?: ReactNode }) {
  return (
    <header className="bg-ink text-page">
      <Container className="flex flex-wrap items-center justify-between gap-4 py-5">
        <Link href="/" className="text-page no-underline hover:text-page">
          <Logo />
        </Link>
        {children}
      </Container>
    </header>
  );
}
