# CHANGELOG

## 2026-12-18 night — GitHub initial upload
- Private repo meghnapaybd-sudo/sms-softcents-com (main): agent-ready docs
  (2a7d973), sanitized PHP source under php/ in 5 parts (0929f75..adc4609),
  Laravel Go app under go/ (e01c9d3) — 713 files total.
- Excluded: .env, credentials, customer data, vendor/node_modules, and 478
  binary/minified public-asset files over snapshot limits. Secret-scan
  re-run before push; a UUID API key in a public docs view and seeder UUIDs
  were sanitized in the staging copy only (rotate/check recommended).


## 2026-12-18
- Migration started: public inventory of sms.softcents.com (200, nginx, pricing/features),
  Bangla migration plan, Laravel Go v0.4.0 core scaffold begun locally (mock gateway only).
- Agent-ready doc set created (README, AGENTS, INSTALL, ARCHITECTURE, MIGRATION_STATUS,
  HANDOFF, DEPLOY). GitHub private repo creation blocked (403) — awaiting Sophia to
  create/select repo; PHP source upload pending server SSH access in agent context.
- Go core scaffold completed locally: models/migrations (13), SMS segment/cost/ledger logic,
  mock gateway (fail-closed otherwise), web+API handlers, React pages; tests/vet/build pass.

## 2026-12-18 (evening)
- Read-only server inventory done (Laravel 10.50.2/PHP 8.2/PostgreSQL 18/RabbitMQ; 28 models, 104 controllers, 41 tables, ~358 routes). PHP source staged + secret-scanned; hardcoded Twilio/RabbitMQ fallbacks sanitized in staging (rotate recommended). GitHub repo still 404 via connector; nothing pushed. Docs updated with parity gaps + server install proposal.
- PostgreSQL driver switch (local): bootstrap drivers postgres+sqlite,
  MariaDB/MySQL removed (live DB is PostgreSQL; framework compiles only
  listed drivers), .env.example/INSTALL updated with postgres:// DATABASE_URL
  form. Verified on local throwaway PostgreSQL 17.5: 14 migrations, seed,
  `/up`+home+pricing+login 200. Live is PG 18 — re-verify before deploy.
- Templates module: model+migration (live-schema column parity), owner-scoped
  CRUD, case-insensitive search (WhereLike — plain LIKE is case-sensitive on
  PostgreSQL), React page + nav, 3 feature tests. Total 22 tests pass;
  vet/build/types clean. Mock gateway only; no server/GitHub changes.
- Server test deploy (evening): Go 1.27.5 / Node v26.15.1 / npm 11.21.3 /
  Laravel CLI 0.5.5 verified on the sms server; app deployed to
  /www/go/sms.softcents.com from a secret-scanned tarball, npm+go build on
  server, isolated PostgreSQL 18 test DB sms_go_test (14 migrations+seed),
  systemd unit sms-go on 127.0.0.1:18080 only, SMS_GATEWAY=mock,
  APP_DEBUG=false. /up, /, /pricing, /login all 200, warm ~5–6ms
  server-local vs live PHP home ~83ms median same-host (caveats in
  MIGRATION_STATUS). Live site/DB/nginx/domain untouched, live 200 verified.
  GitHub meghnapaybd-sudo/sms-softcents-com still 404 — nothing pushed.

## 2026-12-18 (night) — parity modules + new-user E2E
- Templates: delete-all, status-toggle, get-templates popup JSON (all own
  templates incl. inactive, per PHP spec).
- Sender IP whitelist: sender_ips model/migration, CRUD+toggle, IP/CIDR/*
  validation, compat-API IP enforcement (empty active list = unrestricted).
- Inbox: inbox_messages model/migration, list/search/unread filter, mark
  read/all, delete; incoming webhook stores + dedupes by message_id.
- Support tickets: tickets+replies, user create/list/show/reply, admin
  list/status, SMS-<1001+max> numbering. (cb.softcents.com sync not ported.)
- Reseller SP/SSP core: users.parent_id + per-user rates, roles sp/ssp,
  downline create (role rules), rate update, atomic balance transfer with
  ledger. (Impersonation, white-label, profit credit: not yet.)
- Billing core: plans/plan_subscribes/recharges, manual recharge request,
  plan subscribe, admin approve/reject crediting exactly once (status guard;
  PHP double-approve quirk fixed). Online gateway checkout NOT wired.
- Compat APIs: BulkSmsBd (/api/smsapi, smsapimany, getBalanceApi,
  getDeliveryReportApi, v1 alias) + SmsPanel v2/v3 SendSMS/Balance/Status
  with PHP response codes; auth via hashed API key param.
- Queue: SendSmsJob registered (DB queue; worker unit documented, not
  enabled yet), idempotent on already-processed messages.
- Tests: 30 total pass (go vet, npm build, types clean).
- Redeployed to /www/go/sms.softcents.com (sha256-verified tarball, 5 new
  migrations on sms_go_test, plans seeded, systemd sms-go restart, /up 200,
  live https://sms.softcents.com 200 untouched).
- New test user E2E on server test DB: 40/40 steps pass (register, dashboard,
  plans, recharge+admin approve, sender ID+approve, contact/group, template,
  IP whitelist, ticket, mock SMS send, campaigns, reports, inbox, API key,
  API send/balance, compat balance, incoming webhook, logout/login).
  Page/API steps ~2-18ms server-local; register/login ~350ms (password
  hashing). Mock gateway only; no real SMS/payment/balance.
- GitHub meghnapaybd-sudo/sms-softcents-com still 404 via connector at last
  check; staging remains push-ready, nothing pushed to any public repo.

## 2026-12-18 night — parity phase 2 (WHMCS, reseller, CMS, payments structure, import/export, queue/scheduler)
- WHMCS provisioning API: ping/resources/lookup/provision (reuse_and_credit,
  plan snapshot, sender clone shared/exclusive, client_secret shown once,
  hash-only stored)/show/credit (idempotent by reference, SP debited)/
  suspend/unsuspend/terminate/package/password. Bearer API-key operator
  auth (admin/SP), IP whitelist, admin targets never modifiable.
- Impersonation (login-as with session stack + return-to-admin + banner),
  white-label settings, reseller profit credit inside send transaction
  (ancestors earn rate difference) + profit/loss report with presets.
- CMS: public about/privacy/refund/terms/blogs/faqs/services/contact,
  newsletter subscribe, contact messages, admin CMS CRUD.
- Online payments STRUCTURE only: gateway CRUD (config_ref = env var name,
  never secret values), mock checkout (PAYMENTS_MOCK), once-only credit,
  PipraPay/SSLCommerz/bKash webhook endpoints fail-closed without
  PAYMENTS_WEBHOOK_SECRET + valid HMAC. No live wiring/transactions.
- Contacts CSV/XLSX import (header skipped, number|name|email), contacts/
  reports CSV+XLSX export, import template download.
- Queue worker (database driver, queue `sms`) + scheduler commands
  (redispatch queued, low-balance report, plan expiry) as systemd units
  sms-go-queue / sms-go-schedule on the test deploy.
- Tests: 35 pass (vet + types + build clean). Server E2E new test user
  76/76 steps pass; pages ~4-7ms server-local; live PHP untouched (200).
