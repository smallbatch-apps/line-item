import { StepBadge } from "./StepBadge";

const steps = [
  { title: "Sign up and create your org", who: "admin", body: "Use GitHub or Google, then name your org. You become its admin." },
  { title: "Connect your tracker", who: "admin", body: "Connect Jira. A Jira admin approves the connection once." },
  { title: "Invite your team", who: "admin", body: "Create an invite link and send it. Links are single use and expire." },
  { title: "Install and sign in", who: "each developer", body: "Two commands, once per machine. The repo enables the plugin for everyone; then costs follow the branch to the ticket." },
];

export function GettingStarted() {
  return (
    <div className="flex min-w-0 grow basis-130 flex-col gap-5.5 rounded-2xl border border-line bg-surface p-9">
      <div className="flex flex-col gap-2">
        <h2 className="text-2xl font-bold">Getting started</h2>
        <p className="text-body text-muted">From sign-up to your first ticket cost, usually in one sitting.</p>
      </div>
      <ol className="flex flex-col gap-4.5">
        {steps.map((s, i) => (
          <li key={s.title} className="flex items-start gap-3.5">
            <StepBadge n={i + 1} small />
            <div className="flex min-w-0 flex-col gap-1">
              <span className="text-body font-semibold">
                {s.title} <span className="text-fine font-normal text-faint">· {s.who}</span>
              </span>
              <span className="text-sm leading-normal text-muted">{s.body}</span>
            </div>
          </li>
        ))}
      </ol>
      <div className="flex flex-col gap-1.5 overflow-x-auto rounded-button bg-ink px-4.5 py-4">
        <span className="num text-xs text-fine-print"># each developer, once per machine</span>
        <span className="num text-fine whitespace-nowrap text-page">curl -fsSL https://lineitem.work/install.sh | sh</span>
        <span className="num text-fine whitespace-nowrap text-page">line-item login</span>
      </div>
    </div>
  );
}
