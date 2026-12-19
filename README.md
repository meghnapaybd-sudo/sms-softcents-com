# Softcents SMS — sms.softcents.com

Bulk SMS platform (masking / non-masking SMS, sender ID, HTTP API, delivery
reports/DLR, contacts & groups, campaigns, packages/balance, online +
manual payment, reseller SP/SSP tiers) migrated from Laravel PHP to
**Laravel Go** (https://github.com/laravel/go, beta/pre-1.0).

## Current state (2026-12-19, Asia/Dhaka)

- **LIVE on the Go app.** Cutover completed 2026-12-19 ~00:52 with Sophia's
  approval: `sms.softcents.com` and alias `sms.oztor.com` are proxied by
  nginx to the Go app. The old PHP app and its database are kept intact on
  the server for rollback — **do not delete them** without Sophia's approval
  after a stable period.
- All live data migrated A-to-Z and reconciled exactly: 37 users (old
  passwords still work, bcrypt `$2y$`), balances exact to the paisa,
  4,956 SMS history rows, transactions/recharges/subscriptions, sender
  IDs, contacts/groups, plans/prices, settings/content, uploaded files.
  (One temporary API test account created 2026-12-19 still needs deletion;
  see HANDOFF.)
- SMS sending works from the web portal and the API (native + BulkSmsBd /
  SmsPanel compatibility APIs, JSON bodies included). Online payment
  (SoftCents E-Pay / PipraPay) is live with provider-verified, exactly-once
  crediting; bKash is manual (proof + admin approval); SSLCommerz is off
  (was sandbox/inactive in the old system).
- Panel design is an exact replica of the old PHP panel (dashboard, every
  page, edit/approval/table, invoice/payment/gateway, API key and
  documentation pages, homepage) for admin / reseller (SP) /
  sub-reseller (SSP) / customer, mobile responsive. Verified by logged-in
  screenshot audits (desktop + 360/390/430px), 153 Go tests passing.
- This repo is **private**. Owner: Sophia / SOFTCENTS SYSTEMS.

## Start here (any agent — Claude, Codex, Muse, …)

1. Read `AGENTS.md` — hard rules first.
2. Read `docs/HANDOFF.md` — current state at the top, then full history,
   known issues, next tasks in priority order.
3. Read `docs/MIGRATION_STATUS.md` — what is done / remaining.
4. `docs/INSTALL.md` to run it, `docs/ARCHITECTURE.md` for the module/DB/API
   map, `docs/DEPLOY.md` for deploy / backup / rollback.
5. Page-by-page parity checklists: `docs/ADMIN_PAGE_CHECKLIST.md`,
   `docs/CUSTOMER_PAGE_CHECKLIST.md`, `docs/RESELLER_PAGE_CHECKLIST.md`,
   `docs/A_TO_Z_CHECKLIST.md`, `docs/CUTOVER_PLAN.md`.

## Stack

- Live now: Laravel Go app (Go 1.27.5, Node v26.15.1 for the frontend
  build), Inertia + React + TypeScript + Tailwind, PostgreSQL 18
  (`sms_go_prod`), database queue + scheduler (systemd units), nginx
  reverse proxy, Debian 13 + aaPanel server.
- Before cutover: Laravel 10.50.2 / PHP 8.2, PostgreSQL 18, RabbitMQ.
  PHP source snapshot is in `php/` (sanitized: secrets/customer data
  excluded); it is the reference for exact old-panel behaviour.
- Go app source is in `go/` (module `app`). Server copy:
  `/www/go/sms.softcents.com`, binary `./app`, listening on
  `127.0.0.1:18080` only; nginx serves the public domains.

## Repo map

- `go/` — Laravel Go app (live code; `.env`, uploads, build output and the
  compiled binary are never committed)
- `php/` — old Laravel PHP source snapshot (reference only)
- `docs/` — install, architecture, migration status, handoff, deploy,
  checklists, cutover plan
- `README.md`, `AGENTS.md`, `CHANGELOG.md`
