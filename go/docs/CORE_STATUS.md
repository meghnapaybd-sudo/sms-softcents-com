# SoftCents SMS — Laravel Go core status

Last updated: 2026-12-18. This is the pre-parity core scaffold for migrating
sms.softcents.com from Laravel PHP to Laravel Go (go.laravel.com v0.4.0,
Inertia + React + TypeScript + Tailwind). The live PHP app's internal schema
had not been inspected when this was built, so table/column names and rates
are clean-room defaults to be reconciled against the live schema before any
cutover. Nothing here connects to a live database or SMS gateway.

## Safety invariants

- `SMS_GATEWAY=mock` is the only implemented gateway. `sms.MockGateway`
  accepts messages locally and never makes a network call, so no real SMS
  can be sent and no provider balance touched. Any other `SMS_GATEWAY`
  value fails closed (`sms.DisabledGateway`).
- Balance moves only inside this app's own ledger (`users.balance_paisa` +
  `transactions`), in one DB transaction with the user row locked
  (`LockForUpdate`), so concurrent sends cannot overdraw.
- The DLR webhook (`POST /api/dlr`) requires `SMS_DLR_SECRET`
  (`X-DLR-Secret` header, constant-time compare); empty secret rejects all.
  It only updates message status — never charges or refunds.
- API keys are stored as SHA-256 hashes only; the plain key is shown once.
- Money is integer paisa everywhere (100 paisa = 1 taka).

## What exists

- Drivers: PostgreSQL for production (`postgres://` DATABASE_URL, matching
  the live PHP app's PostgreSQL 18), SQLite compiled in for local dev and
  tests (in-memory per test client). MariaDB/MySQL driver removed
  2026-12-18: nothing in this app uses it and the framework compiles only
  listed drivers. Migrations are schema-builder only (no raw SQL); verified
  on a local throwaway PostgreSQL 17.5 instance (14 migrations + seed +
  HTTP smoke 200) — re-verify on PostgreSQL 18 before deploy.
- Models + migrations (indexed, one table per migration):
  users (role admin/customer, balance_paisa), sender_ids, contacts,
  contact_groups + contact_group_members pivot, campaigns, messages
  (DLR status, cost, segments), packages, transactions (ledger), api_keys,
  templates (live-schema parity: name/text/status, owner-scoped CRUD +
  case-insensitive search via WhereLike).
  Every list endpoint paginates with a deterministic order.
- Pure SMS logic (`sms/` package, unit-tested): GSM-7 (160/153, extension
  chars count double) and UCS-2/Bangla (70/67) segment counting, BD mobile
  normalization to 8801… (accepts 01…, +880…, 00880…, bare 1…), masking /
  non-masking per-segment pricing, debit/credit ledger arithmetic, mock and
  disabled gateways.
- Send flow (`actions.SendSMS`, shared by web + API): normalize → price →
  lock balance → debit → campaign + messages → ledger row, atomically.
  `actions.CreditBalance` is the seam for package purchase / bKash later;
  `actions.ApplyDLR` handles delivery reports.
- Web: home + pricing (packages from DB), login/register (session auth,
  throttled login), dashboard, send SMS (single/bulk, live segment/cost
  estimate), contacts CRUD + groups, campaigns list/detail, reports
  (delivery + ledger), sender ID requests, API key management, admin
  overview with sender approval (admin ability check), templates CRUD.
- API: `POST /api/sms/send` and `GET /api/sms/balance` (X-API-Key or Bearer),
  `POST /api/dlr` (shared secret). Insufficient balance → 402, bad number →
  422, bad/missing key → 401.
- Frontend pages: Home, Pricing, Login, Register, Dashboard, SendSms,
  Contacts, Campaigns, CampaignShow, Reports, SenderIds, ApiKeys, Admin,
  Templates.

## Placeholder values (reconcile at parity)

- Rates: masking 45 paisa, non-masking 35 paisa per segment
  (`SMS_MASKING_RATE_PAISA` / `SMS_NONMASKING_RATE_PAISA`), seeded packages
  are demo data. The seeder also creates a demo customer — never seed prod.
- Schema names are new; live PHP tables/columns/status strings must be
  mapped before data migration.

## Not built yet

- Live-schema parity (tables, statuses, sender ID rules, pricing, users).
- Real SMS gateway provider (behind `sms.Gateway`; calls must move after
  the DB commit into a queued job — never inside the send transaction).
- bKash/package purchase checkout (ledger seam exists), file/dynamic/group
  SMS import UI, scheduled campaigns, password reset / email verification,
  reseller roles, admin user/package management, DLR provider format mapping.

## Run locally

```sh
cp .env.example .env        # set DATABASE_URL=sqlite:database/database.sqlite for local
go build -trimpath -ldflags='-s -w' -o sms-app .
./sms-app key:generate
./sms-app migrate --force
./sms-app db:seed --force   # demo data only
SERVER_PORT=18080 ./sms-app # serves on 127.0.0.1:18080
```

Note: `/tmp` on the build VM is a small tmpfs; set `GOTMPDIR` to a disk path
for `go build`/`go vet` or the SQLite driver compile runs out of space.

## Local speed (2026-12-18, this VM, SQLite, seeded)

Binary `sms-app` (38 MB with both drivers at first measure; dropping the
SQLite driver for a PostgreSQL-only production build shrinks it), `curl`
from localhost, warm:

- `GET /up`: ~0.4–0.6 ms
- `GET /` and `/pricing`: ~1.4–2.7 ms with cookie session + memory cache;
  ~23 ms with database session/cache on SQLite (fsync-bound — production
  should use Redis for session/cache, as the PHP stack already has it)

The live PHP home page measured ~1.5 s publicly the same evening, but that
includes network/TLS and production load; re-measure both on the same host
before claiming a production speedup.

## Verify

```sh
go vet ./...
go test ./...               # sms unit tests + feature tests (SQLite, mock gateway)
npm install && npm run types:check && npm run build
```
