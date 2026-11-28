import type { ApiToken } from "@/lib/types";
import { date } from "@/lib/format";
import { RevokeTokenButton } from "./RevokeTokenButton";

export function TokenList({ slug, tokens }: { slug: string; tokens: ApiToken[] }) {
  return (
    <div className="flex flex-col gap-3">
      <p className="text-sm text-zinc-500">
        Run <code className="font-mono">line-item login</code> in a terminal to get a token for each of your orgs.
      </p>
      {tokens.length > 0 && (
        <ul className="divide-y divide-zinc-200 dark:divide-zinc-800">
          {tokens.map((t) => (
            <li key={t.id} className="flex items-center justify-between gap-4 py-3">
              <div>
                <p className="font-medium">{t.label || "CLI token"}</p>
                <p className="text-sm text-zinc-500">
                  created {date(t.created_at)} · {t.last_used_at ? `last used ${date(t.last_used_at)}` : "never used"}
                </p>
              </div>
              <RevokeTokenButton slug={slug} id={t.id} />
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
