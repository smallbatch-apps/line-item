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
- **Attribution.** The work item comes from the branch name (`feature/ABC-123-login` → `ABC-123`), or from an explicit `line-item assign ABC-123`. The category is one of development, test execution, lint, code review, planning, or exploration (agents reading the codebase). Each call's output is attributed to what it does (a test command, an edit). Its input is attributed to what the context is made of. The client keeps a running ledger of the context's composition by category, so a 15k-token test log keeps counting as test cost every time it is re-read from cache, not just the once it was read in. Cache reads are the largest single part of a session's cost (about 45% of this repo's own sessions at list prices), so this is where most of the attribution actually happens.
- **Pricing.** The server prices each record per token type against list prices at ingest, and stores the rates alongside the counts so every row is auditable.
- **Write-back.** On every status transition, a tracker adapter posts a comment with the ticket's cost so far, broken down by category and model. The comments build a timeline of where in the ticket's lifecycle the cost accrued.

**No content leaves the developer's machine.** Records carry IDs, categories, a model name and integer token counts: no prompts, no code, no commands.

## Installing

Each developer, once per machine:

```sh
curl -fsSL https://raw.githubusercontent.com/smallbatch-apps/line-item/main/install.sh | sh
line-item login
```

The first installs the CLI into `~/.local/bin`; the second signs you in through the browser at [app.lineitem.work](https://app.lineitem.work) and stores a token for each org you belong to.

Each repo, once, committed so the whole team gets it: add the plugin to `.claude/settings.json`.

```json
{
  "extraKnownMarketplaces": {
    "line-item": { "source": { "source": "github", "repo": "smallbatch-apps/line-item" } }
  },
  "enabledPlugins": { "line-item@line-item": true },
  "env": { "LINE_ITEM_ORG": "your-org" }
}
```

`LINE_ITEM_ORG` is only needed if you belong to more than one org. Claude Code offers the plugin to anyone who opens the repo; its hooks then capture usage after every response. The plugin downloads the matching `line-item` binary from this repo's GitHub Releases on first use. A tracker connection is optional: without one, costs are still tracked by work item key on the dashboard.

Branches named with a ticket key (`ABC-123-login`) are attributed automatically. Otherwise, `line-item assign ABC-123`. `line-item status` checks the whole setup.

## Status

Running in production at [app.lineitem.work](https://app.lineitem.work): capture with the context ledger, ingest and pricing, the read API and MCP tools, sign-in with orgs and invites, and the Jira adapter. macOS and Linux are supported; Windows isn't yet.

## Repository layout

| Path | Contents |
| --- | --- |
| `go/` | Go module: the client (`cmd/line-item`) and the server (`cmd/line-item-server`) |
| `ts/app` | Next.js web app |
| `plugin/` | Claude Code plugin: manifest, hooks, MCP config, and the launcher in `bin/` |
| `.claude-plugin/` | Plugin marketplace pointing at `plugin/` |
| `infra/` | Dockerfile and local Postgres |
| `docs/design/` | Web app design hand-off |

## Development

Requires Go 1.26 and Docker (for local Postgres).

```sh
make test     # go vet + go test (server tests need `make db`)
make build    # builds plugin/bin/dev/line-item, which the launcher prefers
make install  # also copies it to ~/.local/bin
```

To dogfood the plugin in this repo, add the repo as a local marketplace and install the plugin at local scope:

```sh
claude plugin marketplace add "$PWD"
claude plugin install line-item@line-item --scope local
```

The plugin then runs straight from `plugin/`, and `make build` plus a new session picks up changes.

## Releasing

Bump `version` in `plugin/.claude-plugin/plugin.json`, commit, then tag and push:

```sh
git tag v0.4.0 && git push origin v0.4.0
```

The Release workflow checks the tag matches `plugin.json`, runs the tests, builds macOS and Linux binaries, and publishes them with a `checksums.txt` to a GitHub Release.
