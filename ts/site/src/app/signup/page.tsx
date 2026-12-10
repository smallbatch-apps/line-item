import type { Metadata } from "next";
import { SIGN_IN } from "@/lib/links";
import { Faq } from "@/components/Faq";
import { GettingStarted } from "@/components/GettingStarted";
import { SignupChooser } from "@/components/SignupChooser";
import { SiteFooter } from "@/components/SiteFooter";
import { SiteHeader } from "@/components/SiteHeader";

export const metadata: Metadata = { title: "Start your LineItem trial" };

export default function Signup() {
  return (
    <>
      <SiteHeader>
        <p className="text-sm text-on-dark">
          Already have an account?{" "}
          <a href={SIGN_IN} className="font-semibold text-white hover:text-on-dark-soft">
            Sign in
          </a>
        </p>
      </SiteHeader>
      <main>
        <SignupChooser
          intro={
            <>
              <h1 className="text-display-sm font-bold tracking-tight">Start your free trial</h1>
              <p className="max-w-180 text-lg leading-relaxed text-muted">Every plan starts with a 14-day trial of everything, with no card needed. Pick the plan you expect to use; you can change it any time.</p>
            </>
          }
          gettingStarted={<GettingStarted />}
        />
        <Faq />
      </main>
      <SiteFooter />
    </>
  );
}
