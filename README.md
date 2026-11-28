# line-item

Track what AI-assisted development actually costs, per ticket.

line-item records the token usage of every Claude Code model call, prices it, and attributes it to the work item it was spent on (a Jira or Linear ticket) and to a cost category. It writes a cost breakdown back to the ticket as it moves across the board. The goal is to answer two questions teams currently can't:

- **What did this ticket cost?** Not a monthly bill split across the team, but the actual spend on `ABC-123`, rolled up to its epic.
- **Where does the money go?** Spend split by category and model, so you can see the levers: a test suite whose output floods the context window, code review running on an expensive model, or a lot of usage assigned to no ticket at all.

## How it works

```
developer machine                    line-item server                 tracker
┌────────────────────┐   records    ┌──────────────────────┐  comment  ┌──────────┐
│ Claude Code plugin │ ───────────▶ │ ingest · pricing     │ ────────▶ │ Jira,    │
│ hooks read the     │              │ Postgres · read API  │ ◀──────── │ Linear…  │
│ session transcript │ ◀─────────── │ tracker adapters     │  webhooks └──────────┘
└────────────────────┘  cost query  └──────────────────────┘
```

- **Capture.** A Claude Code plugin runs on `Stop` and `SessionEnd` hooks. It reads the session transcript, including subagent transcripts, and emits one record per model call: token counts by type (input, output, cache writes, cache reads), model, repo, and work item. Records queue in a local outbox and are sent in the background. Coding agents plug in as adapters, just as trackers do; Claude Code is the first.
- **Attribution.** The work item comes from the branch name (`feature/ABC-123-login` → `ABC-123`), or from an explicit `line-item assign ABC-123`. The category is one of development, test execution, lint, code review, or planning. A call's input cost is attributed to what it is reading (for example, the output of a test run), and its output cost to what it does next.
- **Pricing.** The server prices each record per token type against list prices at ingest, and stores the rates alongside the counts so every row is auditable.
- **Write-back.** On every status transition, a tracker adapter posts a comment with the ticket's cost so far, broken down by category and model. The comments build a timeline of where in the ticket's lifecycle the cost accrued.

**No content leaves the developer's machine.** Records carry IDs, categories, a model name and integer token counts: no prompts, no code, no commands.

## Status

Early development. Local capture works and is tested against real transcripts. The server, web app and Jira adapter are next.

## Repository layout

| Path | Contents |
| --- | --- |
| `go/` | Go module: the client binary (`cmd/line-item`) and, soon, the server |
| `plugin/` | Claude Code plugin: manifest and hooks |
| `.claude-plugin/` | Plugin marketplace pointing at `plugin/` |
| `ts/` | Next.js apps (planned) |

## Development

Requires Go 1.26.

```sh
make test    # go vet + go test
make build   # builds plugin/bin/line-item
```

To dogfood the plugin in this repo, add the repo as a local marketplace and install the plugin at local scope:

```sh
claude plugin marketplace add "$PWD"
claude plugin install line-item@line-item --scope local
```

After rebuilding, run `claude plugin update line-item@line-item` so Claude Code picks up the new binary.
