import { readFileSync } from "node:fs";
import path from "node:path";
import type { ReactNode } from "react";

// Renders the small markdown subset the policy generator emits: headings,
// paragraphs, lists, bold and links. The .md files stay the source, so a
// regenerated policy is a drop-in replacement.
export function LegalText({ file }: { file: string }) {
  const md = readFileSync(path.join(process.cwd(), "src/content", file), "utf8");
  const blocks = md.trim().split(/\n\s*\n/);
  return <div className="flex max-w-180 flex-col gap-4">{blocks.map((b, i) => block(b.trim(), i))}</div>;
}

function block(text: string, key: number) {
  const lines = text.split("\n");
  if (/^#{2,3} /.test(text)) {
    return (
      <h2 key={key} className="mt-4 text-lg font-semibold">
        {inline(text.replace(/^#+ /, "").replaceAll("**", ""))}
      </h2>
    );
  }
  if (lines.every((l) => l.startsWith("- "))) {
    return (
      <ul key={key} className="flex list-disc flex-col gap-1.5 pl-5 text-body leading-relaxed text-ink-2">
        {lines.map((l, i) => (
          <li key={i}>{inline(l.slice(2))}</li>
        ))}
      </ul>
    );
  }
  if (lines.every((l) => /^\d+\. /.test(l))) {
    return (
      <ol key={key} className="flex list-decimal flex-col gap-1.5 pl-5 text-body leading-relaxed text-ink-2">
        {lines.map((l, i) => (
          <li key={i}>{inline(l.replace(/^\d+\. /, ""))}</li>
        ))}
      </ol>
    );
  }
  return (
    <p key={key} className="text-body leading-relaxed text-ink-2">
      {inline(lines.join(" "))}
    </p>
  );
}

function inline(text: string): ReactNode[] {
  const out: ReactNode[] = [];
  const pattern = /\*\*(.+?)\*\*|\[(.+?)\]\((.+?)\)/g;
  let last = 0;
  for (const m of text.matchAll(pattern)) {
    out.push(text.slice(last, m.index));
    out.push(
      m[1] !== undefined ? (
        <strong key={m.index} className="font-semibold text-ink">
          {m[1]}
        </strong>
      ) : (
        <a key={m.index} href={m[3]}>
          {m[2]}
        </a>
      ),
    );
    last = m.index + m[0].length;
  }
  out.push(text.slice(last));
  return out;
}
