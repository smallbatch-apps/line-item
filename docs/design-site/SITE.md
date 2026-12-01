# LineItem marketing site — design hand-off

Design reference for the marketing site, a separate Next.js app (`ts/site`)
served on its own subdomain. It shares the product's look but no code with
`ts/app`.

The files in `screens/` are design references, not code to copy: they use a
design-canvas template format (`{{holes}}`, `<sc-for>`, `<sc-if>`) and inline
styles. Read them for layout, spacing, colour and copy, and build the real
pages in Next.js with Tailwind.

Live canvas (owner only), "Marketing site" page:
https://claude.ai/artifact/Y5HowewpaEsTbUTmGgVina

## Pages

| Page | File | Route |
| --- | --- | --- |
| Landing | `screens/Landing.dc.html` | `/` |
| Sign up: plans and getting started | `screens/Signup.dc.html` | `/signup` |

## How the site hands off to the app

The marketing site does no auth. Everything that needs an account links to
the app subdomain:

- **Sign in** (header) → `https://[APP_DOMAIN]/login`
- **Get started** (hero, closing banner) → `/signup`
- **Sign up with GitHub / Google** → `https://[APP_DOMAIN]/login?plan=<starter|team|enterprise>&billing=<monthly|yearly>`
  so the app can carry the chosen plan into org creation. The app needs to
  accept and store these params once billing exists.
- **Enterprise / Contact sales** → `[CONTACT_URL or mailto]`

## Interactive parts

- **Rotating hero headline.** Cycles every 2.6s through verb × agent ×
  tracker combinations ("Track Claude Code costs in Jira", "Manage agent
  spend", "Reduce Codex costs in Linear"…). The `<h1>` has a fixed
  `aria-label` and the rotating text is `aria-hidden`. Reserve the height
  (about three lines) so the page doesn't jump. With
  `prefers-reduced-motion: reduce`, show the first combination and don't
  rotate. Only include agents and trackers that actually ship at launch.
- **Billing toggle** (monthly / yearly) on `/signup` changes the price units.
- **Plan cards** on `/signup` are selectable; the selected plan is outlined
  in accent blue and named in the "Create your account" panel. Default: Team.

## Placeholders to fill before launch

Nothing below is decided. All of it shows in brackets in the screens.

- Prices per plan, yearly discount `[X]%`, trial length `[N]-day`
- Starter developer limit `[N]`
- Whether a card is needed for the trial
- Terms and Privacy policy links
- FAQ answers: what happens when the trial ends, who counts as a developer
- Enterprise items marked `[confirm]` (SSO, audit log) and `[later]`
  (self-hosting)
- Plan names and which features sit in each tier are suggestions

## Copy rules

- Brand is **LineItem** (one word, camel case). The CLI command and package
  name stay `line-item`.
- Agent- and tracker-neutral by default: "your coding agent", "your
  tracker". Name Claude Code, Codex, Jira and Linear only where listing what
  is supported.
- Lead with outcomes (know what work costs, see where it goes, spend less),
  not mechanics. No token counts, models or API details on the landing page.
- Don't call the dashboard optional or second-class: costs live on the
  ticket *and* in the dashboard.

## Tokens

Same palette as the app (see `docs/design/DESIGN.md` if present). Repeated
here so the site stands alone:

| Token | Value | Use |
| --- | --- | --- |
| `bg` | `#F6F6F3` | page |
| `surface` | `#FFFFFF` | cards, white bands |
| `surface-muted` | `#FBFBF9` | feature cards |
| `ink` | `#16181D` | text; header, hero and code panels |
| `ink-panel` | `#22252D` / border `#343844` | sample card in the hero |
| `ink-2` | `#3B3F49` | list text |
| `muted` | `#5A5F6B` | body copy on light backgrounds |
| `on-dark` | `#B9BDC8` | body copy on dark; `#8E93A0` for fine print |
| `border` | `#E2E3DE` | card borders, section rules |
| `accent` | `#2448C9` | primary buttons, closing banner |
| `accent-strong` / `accent-tint` | `#1A3596` / `#E6ECFF` | badges, step numbers |
| `accent-on-dark` | `#7EA0FF` | agent word in headline, kicker, logo |
| `tracker-on-dark` | `#F0A04B` | tracker word in headline |
| `tracker-tint` / `tracker-ink` | `#FFF0DD` / `#8A4B0B` | tracker chips |
| `ok-tint` / `ok-ink` | `#E7F3EC` / `#1E6B43` | "Shared with LineItem" box, plan ticks |

Category colours in the hero sample card (on dark): development `#7EA0FF`,
testing `#F0A04B`, planning/research `#4FC1AE`, code review `#B9BDC8`.

## Type and layout

- **Inter** for everything, **JetBrains Mono** for amounts, ticket keys,
  commands and the kicker line. Load both with `next/font/google`.
- Content width 1180px with 32px side padding; sections 96px apart
  vertically (72px for the FAQ band).
- Sizes: hero h1 56/700 (signup h1 44), section h2 38/700, card h3 19–22,
  body 15–17, hero lead 19, fine print 12–13.
- Buttons 48px tall (52px in the closing banner), 10px radius.
- Step cards: the number badge (32px, accent tint) sits on the same line as
  the step title.
- Everything wraps to one column on phones; the header nav wraps under the
  logo.

## Suggested build order

1. Scaffold `ts/site` as a standalone Next.js app with the tokens and fonts.
2. Landing page, static first, then the rotating headline.
3. `/signup` with plan cards and the billing toggle, links into the app.
4. Fill placeholders once the business model is settled.
