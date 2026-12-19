# MIGRATION STATUS

Updated: 2026-12-18 night (parity phase 2 + E2E 76/76 done). Laravel Go v0.4.0 (beta/pre-1.0).
Live PHP inventoried read-only: Laravel 10.50.2 / PHP 8.2 / PostgreSQL 18 /
RabbitMQ queue; 28 models, 104 controllers, 267 views, 41 tables, ~358 routes.

| Module | PHP inventoried | Go built | Tests | Speed vs PHP | Notes |
|---|---|---|---|---|---|
| Public pages/pricing | yes (web 58 routes) | core scaffold | | PHP home ~1.4–2.0s public | CMS pages/blogs/faqs/services/newsletter/contact DONE |
| Auth (login/register/SSO) | yes (auth 13 routes) | core (no SSO) | | | SSO + 2-step register parity TBD |
| Dashboard (user) | yes (user 99 routes) | core scaffold | | | most user pages missing |
| SMS send/campaign (mock) | yes | core scaffold | 19 pass | | SendSmsJob on database queue + worker/scheduler units DONE (RabbitMQ driver not used in Go) |
| Contacts/groups | yes (4,018 contacts) | core scaffold | | | CSV/XLSX import + CSV/XLSX export DONE |
| Reports/DLR | yes | core scaffold | | | advanced reports/analytics missing |
| HTTP API | yes (api 39 routes) | core + BulkSmsBd/SmsPanel compat + incoming | pass | compat balance ~2ms server-local | WHMCS provisioning DONE; compat auth via hashed API key (PHP client_id/secret not stored) |
| Plans/balance/recharge | yes (plans/recharges/txns) | plans+recharges+subscribes, manual approve once-only | pass | billing page ~9-14ms | gateway CRUD + mock checkout + fail-closed webhooks DONE; live PipraPay/SSLCommerz/bKash NOT wired (needs credentials+approval) |
| Sender IDs / sender IPs | yes (209 senderids) | sender IDs + IP whitelist CRUD/toggle | pass | ~10ms | admin sender-IP panel missing |
| Templates / inbox | yes | templates CRUD+search+delete-all+toggle+popup; inbox list/read/delete + incoming webhook | pass | ~7-12ms | admin inbox sync missing |
| Admin | yes (admin 113 routes) | core scaffold | | | gateways/tariff/queue-monitor/users missing |
| SP / SSP reseller tiers | yes (sp 51 + ssp 46 routes) | core: downline create/rate/balance transfer | pass | | impersonation + white-label + profit credit/report + gateways DONE |
| Support tickets | yes | user+admin tickets/replies/status | pass | ~11ms | CB ticket sync missing |
| Roles/permissions | spatie (4 roles/83 perms) | role string only | | | permission parity missing |
| PHP source -> GitHub | staged+scanned | PUSHED 2026-12-18 night, main, 713 files | scan done* | | docs 2a7d973, php/ 0929f75..adc4609, go/ e01c9d3; 478 binary/minified assets omitted |
| Server deploy /www/go/... | Go 1.27.5/Node 26.15.1 installed | deployed 2026-12-18 eve, systemd sms-go, 127.0.0.1:18080 | /up+/+pricing+login 200 | warm ~5–6ms vs PHP home ~83ms same-host (caveats below) | test DB sms_go_test (PG 18), mock gateway, live untouched |
| Domain switch / PHP removal | — | NOT started | | | separate backed-up step |

\* Secret scan found hardcoded fallback credentials (Twilio, RabbitMQ) in PHP
source; sanitized in staging copy only. Rotate those credentials.

## Parity gap summary
Go scaffold: ~10 models / ~25 routes. Live: 28 models / 41 tables / ~358 routes.
Biggest gaps: SP/SSP tiers, plans+recharge+payments, gateway management +
real drivers, compat APIs, inbox, support tickets, CMS content,
permissions, RabbitMQ job parity, Excel import/export, cron schedule/status.
PostgreSQL driver switch DONE locally 2026-12-18 (see below); templates
module built the same day.

## Test & speed results (2026-12-18, local)
- `go vet ./...` clean; `go test ./...` PASS (22 tests: 19 core + 3 templates).
- `npm run build` + `npm run types:check` PASS.
- PostgreSQL switch verified on a local throwaway PostgreSQL 17.5 instance
  (embedded binaries; live is 18 — re-verify on 18 before deploy): all 14
  migrations ran, seed OK, binary served `/up`, `/`, `/pricing`, `/login`
  200 on PostgreSQL. `templates` column types match live exactly
  (bigint/varchar/text/boolean/timestamp). MariaDB/MySQL driver removed:
  live DB is PostgreSQL, nothing in this app uses MariaDB, and the framework
  compiles only listed drivers. SQLite kept for local dev/tests.
- Live PHP home ~1.5s public — not same-host; no production speedup claimed yet.

## Server deploy + speed (2026-12-18 evening, sms server)
- Deployed to /www/go/sms.softcents.com (secret-scanned tarball, sha256
  verified): npm install + npm run build, go build (61M binary), APP_KEY
  generated on server, 14 migrations + seed on isolated PostgreSQL 18 test
  DB `sms_go_test` (own user, server-generated password only in .env 600;
  live DB sms_softcents untouched). Runs as systemd unit `sms-go`
  (User=www, enabled at boot, Restart=on-failure) on 127.0.0.1:18080 only;
  SMS_GATEWAY=mock, APP_DEBUG=false. No public port/domain/nginx change;
  live https://sms.softcents.com verified 200 after deploy.
- Server-local curl, 6 runs each (first = cold): Go /up 200 ~0.6–1.1ms;
  Go / 200 cold 954ms then 273/45ms warm-up, warm ~5.8–8.0ms (2.7KB);
  Go /pricing 200 ~5.1–6.8ms; Go /login 200 ~4.2–5.1ms. After
  `systemctl restart sms-go`: /up 200 in 1.0ms, / 200 in 26ms. RSS ~39MB.
- Same-host live PHP home (via nginx on 127.0.0.1 with SNI): 200,
  ~79–102ms, median ~83ms, 87KB HTML.
- Caveats — not apples-to-apples: PHP page is full server-rendered CMS
  content over TLS+nginx with live data; Go page is a 2.7KB Inertia shell
  (JS bundle loads separately) over plain localhost HTTP against a
  near-empty test DB, and Go parity is still a scaffold. So "~14x faster
  home response server-local" is indicative only, not a production claim.
  Per-module speed comparison still required as parity modules land.

## Night parity + E2E (2026-12-18)
- 30 tests pass total; vet/build/types clean. Redeployed to server test app
  (5 new migrations on sms_go_test, plans seeded from public pricing).
- New test user E2E (server, test DB, mock gateway): **40/40 steps pass** —
  register/login/dashboard, plans, recharge + admin approve (balance
  50000 paisa credited), sender ID + admin approve, contact/group, template,
  IP whitelist, ticket, mock SMS send, campaigns, reports, inbox, API key,
  API send (201) + balance, BulkSmsBd/SmsPanel compat balance, incoming
  webhook -> inbox. Timings server-local: pages/APIs ~2-18ms; register/login
  ~350ms (bcrypt). Script: hidden_files/e2e_test_user.py (rerunnable).
- Screenshots: no browser available on VM/server this phase; not taken.
- Still missing for full parity: WHMCS, online payments, real gateways,
  impersonation/white-label/profit, CMS pages, Excel import/export,
  permissions granularity, queue worker enablement, CB sync.

## Night update 4 (2026-12-18)
- Inbox sync polling, gateway balance/DLR poll, per-gateway DB config
  selection, per-user permission UI, admin user create/edit/tariffs,
  options/settings + import rehearsal (4/4 keys from rehearsal copy).
- A-to-Z checklist (A_TO_Z_CHECKLIST.md): 132 items, 20 done /
  75 partial / 37 missing — full parity is NOT complete; missing
  includes forgot/reset password, legacy URL redirects,
  notifications, mail, legacy payment callbacks, file migration.
- 74 go tests pass (vet/types/build clean); server test deploy
  redeployed, E2E 76/76, pages ~5-8ms server-local, live PHP 200
  untouched, mock gateway, no real SMS/payment.
- Final GitHub batch staged locally secret-scanned, awaiting Sophia's
  one-time allow for a single final push.
