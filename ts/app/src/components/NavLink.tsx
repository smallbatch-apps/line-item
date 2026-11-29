"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";

export function NavLink({ href, icon, children }: { href: string; icon: ReactNode; children: ReactNode }) {
  const active = usePathname() === href;
  const tone = active ? "bg-accent-tint text-accent-strong hover:text-accent-strong" : "text-ink-2 hover:bg-hover hover:text-ink";
  return (
    <Link href={href} aria-current={active ? "page" : undefined} className={`flex h-10 items-center gap-2.5 rounded-lg px-3 text-sm font-medium no-underline ${tone}`}>
      {icon}
      {children}
    </Link>
  );
}
