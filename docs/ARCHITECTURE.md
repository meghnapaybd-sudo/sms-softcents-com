# ARCHITECTURE

Updated: 2026-12-19. The Go app is LIVE; the old PHP system is kept for
rollback and as the exact-behaviour reference (`php/` in this repo).

## Live system (verified 2026-12-19)

- Server: Debian 13, aaPanel, nginx 1.28.3, PostgreSQL 18.7, Redis.
  Go 1.27.5 (`/usr/local/go`), Node v26.15.1 + npm 11.21.3
  (`/www/server/nodejs/v26.15.1`), Laravel CLI 0.5.5.
- Go app: `/www/go/sms.softcents.com`, compiled binary `./app`, systemd
  unit `sms-go` (User=www, Restart=on-failure) on `127.0.0.1:18080` only.
  nginx proxies `sms.softcents.com` and alias `sms.oztor.com` to it.
- Queue/scheduler: systemd units `sms-go-queue` (database queue,
  SendSmsJob) and `sms-go-schedule` (redispatch queued, low-balance,
  plan expiry, gateway balance/DLR polling, inbox sync).
- Production DB: PostgreSQL `sms_go_prod` (own user; password only in
  server `.env`, chmod 600). Test DB `sms_go_test`, rehearsal DBs and a
  Shannon staging copy (`/www/go/sms-staging-scan`, stopped) also exist.
- Old PHP: `/www/wwwroot/sms.softcents.com` (Laravel 10.50.2 / PHP 8.2)
  with its PostgreSQL DB and RabbitMQ — intact, not serving traffic,
  rollback only. Do not delete without Sophia's approval.
- Shannon (AI pentester): `/www/shannon`, runs as user `shannon` with
  Docker; config in `/home/shannon/.config/shannon/` (600). Staging/test
  targets only, never production.

## Go app structure (`go/`)

Laravel Go (beta) + Inertia/React/TypeScript/Tailwind. Key areas:
`handlers/` (web, admin, reseller, api incl. compat), `models/`,
`services/` (SMS gateway drivers, payments, mail), `sms/` (segment
counting GSM-7 160/153 + UCS-2/Bangla 70/67, BD number normalization,
cost/ledger), `routes/`, `database/` (migrations/seeders),
`resources/js` (React pages, one per old-panel page), `tests/`.
Drivers compiled in: `postgres` + `sqlite` (local dev/tests); MariaDB
removed. Money is integer paisa in the ledger.

## Roles and panels

Admin, reseller (SP), sub-reseller (SSP), customer — old-panel menus,
pages and labels exactly; DB-backed roles/permissions (spatie-style,
83-permission catalogue) plus per-user overrides; impersonation
(Login As) with return banner; white-label/reseller profit; each role
sees only its own features.

## SMS flow

Send (web quick/group/bulk/campaign, native API, BulkSmsBd/SmsPanel
compat APIs — GET/form/JSON) → validate numbers → segment count → cost
= segments × tariff rate (masking/non-masking) → atomic balance debit +
ledger → queue job → gateway driver (WhiteInfoBD default; per-sender
gateway row selects Anbernet/Sys/Panel/Twilio etc.; credentials only as
server env references) → message row → DLR webhook/polling updates
status → reports. No sender selected = user's approved default sender.
Sender IP whitelist enforced on compat APIs. Incoming SMS webhook with
dedupe feeds the inbox.

## Payments flow

Plans/subscriptions, recharges, manual bKash (proof upload + admin
approval, credit exactly once), online SoftCents E-Pay (PipraPay hosted
checkout; webhook + browser return both verify with the provider and
match the stored payable amount before crediting, exactly once across
races; payload status/amount never trusted). SSLCommerz present but off.
WHMCS provisioning API, CB SSO (HMAC, 90-second window, fail-closed)
and CB ticket webhook included.

## Data

Migrated A-to-Z from the PHP DB and reconciled exact (users, balances,
SMS history, transactions, sender IDs, contacts/groups, templates,
plans, settings/content, uploaded files). Legacy history lives under
`legacy_import` campaigns and is included in quick reports like PHP did.
Duplicate contacts/sender IDs from the live DB were deduped (earliest
kept); 7 duplicate legacy `client_id`s were suffixed.

## Public site

Old homepage sections with live manage-pages/CMS content (banner,
features, services, FAQs, pricing packages, testimonials), pricing,
blogs, about/contact/privacy/refund/terms, register (2-step, terms
required), login (email or username), API documentation page.
