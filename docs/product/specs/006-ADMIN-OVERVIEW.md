# Administrator overview

Status: implemented (Web and backend)
Decision date / owner: 2026-12-05, owner (Hasyame), in the Claude Code session that built it

## Goal and user experience

The owner wants to know how many people use the account server without opening
an SSH session and querying SQLite. An account named by the server becomes an
administrator. Signed in, its account menu (the initial in the top bar) and its
account page show an Administration entry leading to `/settings/admin`. The page shows counts at the top, then every account.

## Canonical behavior and business rules

- Read-only. There are no actions: no deletion, no device revocation, no
  password or recovery reset. Erasing an account stays its owner's act, with
  the owner's password.
- Figures: accounts, accounts awaiting address confirmation, signed-in devices,
  accounts active in the last 24 hours, 7 days and 30 days (a device of the
  account seen in that window), and accounts created in the last 7 and 30 days.
- List, per account: pseudonym, creation date, address confirmed or not,
  number of signed-in devices, latest device activity (none once every
  device has signed out). Most recent activity first.
- Never shown: the address, tokens, hashes, device names, record contents.
- The live probe's accounts (`liveprobe-*`, deploy/live-probe.py) are listed
  and marked, and excluded from every figure.
- People who use Thwart without an account are not counted anywhere. This is
  stated on the page. No tracking or analytics is added to count them: the
  figures come only from data the account server already holds to work.

## API and data impact

- `GET /v1/admin/overview`, behind the device token like every authenticated
  route, then restricted to the handles named by the API's `-admin` flag
  (comma-separated, case-insensitive, empty by default). Everyone else receives
  `not_found`, as for a route that does not exist. Refusals are not logged
  (the account menu and page ask when opened); each administrator read is.
- Response: `generatedAt`, `figures` (`accounts`, `unconfirmed`, `devices`,
  `activeDay`, `activeWeek`, `activeMonth`, `newWeek`, `newMonth`) and
  `accounts` (`handle`, `createdAt`, `lastSeen` or null, `devices`,
  `verified`, `probe`).
- No migration, no new stored field, no sync or backup impact. The role cannot
  be granted through the API; removing it is a restart without the flag.
- Route `/settings/admin`: private (noindex), not in the sitemap, no navigation
  tab. nginx already serves `/settings/...` paths to the app, so no nginx change.

## Platform requirements

| Web/PWA | Android | Legitimate differences |
|---|---|---|
| `/settings/admin` page, account-menu and account-page entries | No impact | An operator tool for the server this repository deploys; the phone has no use for it. |

## Edge cases and acceptance criteria

- No `-admin` flag: nobody, including the owner, gets an answer (Go test).
- Non-administrator, missing or unknown token: `not_found` or `unauthorized`;
  the account menu and page show no entry (Go test; client hides the entry on any failure).
- An account with no device, an unconfirmed account and an old inactive account
  are counted in the right figures (Go test).
- The response never contains an address or credential (Go test).
- Signed out on `/settings/admin`: asks to sign in with an administrator account.
- A narrow screen scrolls the list inside its own box.

## Decisions and delivery

| Question | Web behavior | Android behavior | Owner decision and date |
|---|---|---|---|
| Scope | Figures and account list, read-only | None | Figures + list, no actions; 2026-12-05 |
| Who is an administrator | `-admin` flag on the API | None | Server flag, not a database column; 2026-12-05 |

Web revision / PR and checks: branch `feat/admin-overview`; `npm run check`,
`npm run build`, all `test:*` scripts.
Android revision / PR and checks: none required.
Backend revision / deployment dependency: `server/admin.go`. Promote the API
with *Release the API*, then add `-admin Hasyame` to the live unit with a
drop-in (docs/deployment.md, "Administrator overview").
