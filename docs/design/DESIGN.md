# line-item web app — design hand-off (v1)

Source of truth for the look of the web app in `ts/app`. The screens in
`screens/` are design references, not code to copy: they use a design-canvas
template format (`{{holes}}`, `<sc-for>`, `<sc-if>`) and inline styles. Read
them for layout, spacing, colour and copy; build the real thing with the
existing Next.js components and Tailwind.

Live canvas (owner only): https://claude.ai/artifact/Y5HowewpaEsTbUTmGgVina

All numbers, names and keys in the screens are sample data. Real values come
from the Go API.

## Screens

| Screen | File | Route | Existing pieces to restyle |
| --- | --- | --- | --- |
| Sign in | `screens/SignIn.dc.html` | `/login` | `SignInButtons` |
| Costs dashboard | `screens/Dashboard.dc.html` | `/orgs/[slug]` | `WorkItemTable`, `Card` |
| Work item detail | `screens/WorkItem.dc.html` | new: `/orgs/[slug]/items/[key]` | `Card` |
| Members and invites | `screens/Members.dc.html` | `/orgs/[slug]` members section, or `/orgs/[slug]/members` | `MemberList`, `InvitePanel`, `RemoveMemberButton` |
| Settings | `screens/Settings.dc.html` | `/orgs/[slug]/settings` | `JiraCard`, `DisconnectJiraButton`, `TokenList`, `RevokeTokenButton`, `DeviceApproveForm` |

`/device` (CLI approval), `/orgs` (create org) and `/invite/[token]` are not
drawn. Style them with the same tokens: a centred 400px card like the sign-in
form.

## Scope check against `v1 scope`

The scope doc says the web app shows "a plain list of work items and their
costs, plus the org's unassigned spend", and lists dashboards and trend charts
as out of scope. The design goes slightly past that:

- **In v1 scope:** work item list with cost, unassigned spend, members, roles,
  invite links, CLI token approve/revoke, Connect Jira.
- **Beyond v1, optional:** the four stat tiles, the period switcher, the
  spend-by-category bar, and the whole work item detail page (category ×
  model table and cost timeline). The read API already returns cost per work
  item by category and model, so the detail table is cheap; the timeline needs
  the posted-comment history, which the API may not expose yet.

Decide before building which of the optional parts go in.

## Layout

- Sidebar (220px) + content column (`max-width: 1220px`, settings 1000px),
  padding 32px top, 40px sides. The row wraps on narrow screens so the
  sidebar stacks above the content.
- Sidebar: wordmark, org switcher button, nav (Costs, Work items, Members,
  Settings), current user and role pinned to the bottom.
- Sections are white cards: 1px border, 12px radius, 20–24px padding,
  28px gap between sections.
- Wide tables sit in an `overflow-x: auto` wrapper.

## Tokens

| Token | Value | Use |
| --- | --- | --- |
| `bg` | `#F6F6F3` | page |
| `surface` | `#FFFFFF` | cards |
| `surface-muted` | `#FBFBF9` | sidebar, total rows, read-only inputs |
| `ink` | `#16181D` | text, primary dark buttons |
| `ink-2` | `#3B3F49` | secondary text in tables |
| `muted` | `#5A5F6B` | labels, captions (passes 4.5:1 on white) |
| `faint` | `#6B707C` | tertiary text |
| `border` | `#E2E3DE` | card borders, table header rule |
| `border-row` | `#EEEEEA` | table row rules |
| `border-input` | `#D6D7D2` | inputs, secondary buttons |
| `accent` | `#2448C9` | primary action, links, active nav |
| `accent-strong` | `#1A3596` | link hover, text on accent tint |
| `accent-tint` | `#E6ECFF` | active nav, info banners, In Progress badge |
| `warn-tint` / `warn-ink` / `warn-border` | `#FFF6EC` / `#8A4B0B` / `#F2D3AE` | unassigned spend |
| `ok-tint` / `ok-ink` | `#E7F3EC` / `#1E6B43` | Done badge, Connected |
| `danger-ink` / `danger-border` | `#A3271B` / `#E8B4AE` | Revoke, Remove, Disconnect |

Category colours (used in the bar, legend and detail table; they differ in
lightness as well as hue):

| Category | Colour |
| --- | --- |
| Development | `#2448C9` |
| Test execution | `#E08A2E` |
| Planning / research | `#7FA1F5` |
| Code review | `#8A5A1E` |
| Lint | `#B9BDC8` |

Status badges: pill, 12px/600, 3px × 10px padding. In Progress = accent tint,
QA = `#FFF0DD` / `#8A4B0B`, Done = ok tint, To Do = `#EEEEEA` / `#3B3F49`.

## Type

- **Inter** for UI (400, 500, 600, 700). Replace the current Arial and Geist
  in `globals.css` and `layout.tsx` via `next/font/google`.
- **JetBrains Mono** for money, keys, token IDs and CLI commands, with
  `font-variant-numeric: tabular-nums` so columns of costs line up.
- Sizes: page title 28/700, section title 17/600, body and table 14, labels
  and captions 13, table headers 12/600, stat values 30/500 mono.

## Components

- **Button, primary:** accent fill, white 14/600 text, 8px radius, 44px tall.
- **Button, dark:** ink fill (Save, GitHub sign-in).
- **Button, secondary:** white, `border-input` border, ink text.
- **Button, danger:** white, `danger-border` border, `danger-ink` text.
- **Stat tile:** label 13/500 muted, value 30 mono, note 13 muted. The
  unassigned tile uses the warn colours.
- **Table:** header 12/600 muted, cells 14 with 14px × 16px padding, money
  right-aligned in mono, work item keys as mono links.
- **Banner:** tinted box (accent or warn), 10–12px radius, title 14–15/600
  plus 13px detail. Used for a new invite link and a pending CLI approval.
- Touch targets are at least 44px; icon-only controls need `aria-label`.

## Suggested build order

1. Tokens and fonts in `globals.css` / `layout.tsx`; restyle `Button` and `Card`.
2. App shell: sidebar layout for `/orgs/[slug]/*`.
3. Sign in, then the dashboard work item table and unassigned row.
4. Members and invites, then settings (Jira, tokens, device approval).
5. Optional extras from the scope check above.
