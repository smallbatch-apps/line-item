"use client";

import { useEffect, useState } from "react";

// Only agents and trackers that ship today. Add Codex, Linear and others as
// their adapters land.
const heads = [
  { verb: "Track", agent: "Claude Code", noun: "costs", tracker: "Jira" },
  { verb: "Manage", agent: "agent", noun: "spend", tracker: "" },
  { verb: "Understand", agent: "Claude Code", noun: "usage", tracker: "Jira" },
  { verb: "Reduce", agent: "agent", noun: "costs", tracker: "" },
  { verb: "Track", agent: "agent", noun: "usage", tracker: "Jira" },
  { verb: "Manage", agent: "Claude Code", noun: "spend", tracker: "" },
];

export function RotatingHeadline() {
  const [i, setI] = useState(0);

  useEffect(() => {
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    const t = setInterval(() => setI((n) => (n + 1) % heads.length), 2600);
    return () => clearInterval(t);
  }, []);

  const h = heads[i];
  return (
    <h1 aria-label="Track, manage and reduce AI coding agent usage in Jira" className="min-h-46 text-display leading-display font-bold tracking-tight">
      <span aria-hidden="true">
        {h.verb} <span className="text-accent-on-dark">{h.agent}</span> {h.noun}
        {h.tracker && (
          <>
            {" "}
            in <span className="text-tracker-on-dark">{h.tracker}</span>
          </>
        )}
        .
      </span>
    </h1>
  );
}
