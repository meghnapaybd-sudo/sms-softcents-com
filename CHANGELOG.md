# CHANGELOG

## 2026-12-19 — API Key page, Documentation, homepage restored
- /api-keys + developer-options render the old "Api Key & Secret" page
  (client ID/secret, Re-Generate, API samples); sc_ keys table kept below.
- /docs rebuilt as the old API documentation page (hero, TOC sidebar,
  params/snippets for GET/POST, error codes, compat endpoint tables).
- Homepage + reseller alias home restored to old sections with live
  manage-pages/CMS content. Verified desktop+mobile screenshots, live 200.

## 2026-12-19 — Shannon installed; staging scan attempt
- KeygraphHQ/shannon installed on the sms server (Docker, user `shannon`),
  AgentRouter key configured server-side (DeepSeek V4.1 Flash only).
- Staging-copy scan could not complete with DeepSeek (agent phases fail
  provider-side); frontier-model key needed. Read-only security issue
  list recorded in HANDOFF; Sophia deferred fixes. Never run on production.

## 2026-12-19 — mobile responsive + quick-SMS/API sending fixes
- Phone layout rework: card tables, compact filters, 2-column KPI,
  drawer sidebar; 977 page checks at 360/390/430px, 0 overflow.
- Gateway env: config marker no longer disables DB gateway rows;
  default sender = approved sender (web + API + compat); gateway
  rejections are form errors, not 500. Verified with authorized test SMS.

## 2026-12-19 — online payment live (PipraPay)
- SoftCents E-Pay hosted checkout wired; webhook + return verify with
  provider, amount match, exactly-once credit; forged payloads rejected.
  bKash manual unchanged; SSLCommerz stays off (sandbox/inactive).

## 2026-12-19 — API JSON body fix (customer complaint)
- Compat API params now read JSON bodies like PHP $request did;
  Node/axios JSON POSTs to /api/v1/send-sms no longer get 401.
- PHP auth aliases (ClientId/account_id) and combined
  "clientId:clientSecret" secret accepted; native API auth shares
  Sanctum id|token lookup.
- Verified live: JSON send 200, provider SMS20036, 35 paisa once.

## 2026-12-19 — live report/login-as/full-panel audit fix
- Quick/group reports now include legacy-imported SMS history with
  real sender/user/source/operator/IP columns and working filters.
- 28 imported customers role user->customer (Manage Customers was
  empty); admin filter accepts both.
- Old-style Recharge/Tariff/Login As buttons on admin user lists +
  user overview; impersonation banner corrected.
- Sender IP whitelist 500 fixed (NULL note).
- Full-panel screenshot audit: 638 checks admin/SP/SSP/customer
  desktop+mobile + detail pages, 0 overflow, dashboards match old.

## 2026-12-19 — LIVE CUTOVER (Sophia approved)
- sms.softcents.com (+ sms.oztor.com alias) switched from PHP to the
  Go app via nginx proxy; PHP app/DB kept intact for rollback.
- Backup /www/go/cutover-backup-20261219-005011 (DB dump, uploads,
  vhosts, envs, checksums). Queue 0 before switch.
- Final import to sms_go_prod: users 37, balance exact, messages
  4,956, options via scrubbing settings:import. SMS gateway live
  (whiteinfobd default, per-sender rows apply); PAYMENTS_MOCK=false
  until real online checkout wiring. Preview :8443 closed.
- Verified live 200s, login flow, API 401 unauth, units active.

## 2026-12-19 — page-fix final phase (dashboard mobile, tap targets, notifications)
- Dashboard mobile wide element fixed: min-w-0/max-w-full chain on
  root/grid/cards/chart body (720-wide SVG min-content was pushing
  the chart card to 574-746px on phones, all roles).
- Global mobile tap targets (<=767px CSS only, desktop untouched):
  buttons/summary/selects/inputs min-height 38px, toggle switch
  32px, table/nav/header action links 38px, checkbox/radio 24px.
- Legacy Bangla notification rows render in English
  (Notifications.tsx LEGACY_TEXT, shared with admin page).
- Local verification: 164-entry audit (5 roles x desktop/360/390/
  430) all 200, 0 overflow/wide/crash/Bangla; smallTap only 24px
  checkbox/radio. types/build/go vet/go test pass (153 runs).
- Deployed to preview server (sha256 tarball, no .env overwrite,
  sms-go/queue/schedule active, preview /login 200, live PHP 200
  untouched). Billing date filter timezone fix (server-local
  dates) after a midnight-boundary test failure on server; server
  go vet/test/types all pass. Test-DB Bangla notification rows
  (8) rewritten English; server audit 164 entries all 200, 0
  wide/overflow/Bangla, smallTap only 24px checkbox/radio.
  No GitHub push.
- Next: A-to-Z data migration rehearsal + reconcile, switch only
  after Sophia permission with backup+rollback.

## 2026-12-18 late night — panel labels/layout aligned to old panel
- Admin Users list-first English table (create form removed from top,
  blue heading band + count + green Create, role headings, one-row
  English filters, overlay modals); Tariffs old English heading/labels
  (Tariff Management, Multiple Tariff Update); SMS Gateways list-first;
  Sender Ids/Profit & Loss/Settings/Queue/Dashboard/Login/Layout
  English labels; "Admin — X" titles renamed to old-panel names.
- Types/build + go vet + full go test pass; preview redeployed,
  headless screenshots verified, live PHP 200 untouched, no GitHub push.

## 2026-12-18 late night — all panel pages, old-panel design
- Every old PHP panel page now has its own Go page (Quick/Group/Bulk SMS,
  recipient-list campaigns, Contacts Book split, My Tariff, Messages,
  Payments checkout mock, reseller create/manage/edit/tariffs/recharge/
  gateways/traffic, admin sender-ids/campaigns/users/website/roles/
  permissions edit UI with DB role permissions).
- Shell/dashboard/login rebuilt to Sophia's screenshots of the old panel
  (TEXTSMS logo, white header, black sidebar menu order, Filter Data +
  10 stat cards + gateway balances + hourly chart + donut + new customers).
- Checklists: ADMIN/CUSTOMER/RESELLER_PAGE_CHECKLIST.md. 153 tests pass,
  preview redeployed, live untouched, no GitHub push (final batch rule).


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

## 2026-12-18 night 3
- SSO, permissions, admin panels, SMS gateway drivers + DLR parser,
  2-step register; 53 tests pass; E2E re-run no FAIL; contact slug fix.
- Server credential wiring (names only), one authorized test SMS
  (provider code 1000/processing), data migration rehearsal verified
  (41 tables/10,085 rows/balance exact; Go-schema import rehearsal).
- Remaining PHP text assets pushed (6 chunks, 230 files); final
  Go+docs batch staged for one final push.

## 2026-12-18 night 4
- Inbox sync polling, driver balance/DLR poll, per-gateway DB config
  selection; per-user permission UI, admin user create/edit/tariffs;
  options/settings table + admin UI + import rehearsal (4/4 keys);
  A-to-Z checklist audit (132 items: 20 done/75 partial/37 missing).
- 74 go tests pass; redeployed test app; E2E 76/76; pages ~5-8ms
  server-local; live PHP untouched. Final GitHub batch staged, not
  pushed (one final push after Sophia allows once).

## 2026-12-18 late night — A-to-Z chunks A-D
- Auth/mail/notifications/profile, legacy redirects/docs/payment
  callbacks, gateway selection + admin catalogues, queue actions,
  named reports, uploaded-file rehearsal, CB ticket sync/lookup,
  cutover plan. Checklist 132: done 39 / partial 89 / missing 4.
  95 tests pass, E2E 152 PASS, redeployed test DB, live untouched.

## 2026-12-18 night — Sophia preview access
- Temporary basic-auth preview at https://sms.softcents.com:8443 -> Go test
  app (127.0.0.1:18080, test DB, mock gateway); live PHP site untouched (200).
- Four test accounts created (admin/reseller/sub-reseller/user hierarchy with
  test balances); all logins verified through the preview URL. Passwords
  shared with Sophia only. Close instructions in docs/HANDOFF.md.

## 2026-12-18 night — mobile responsive fix
- Sophia reported the preview was not mobile responsive (nav links wrapped
  over ~5 lines on her phone). Layout now uses a hamburger menu under the
  md breakpoint: logo + Logout + menu button on one line, all nav links
  (incl. admin) in a collapsible drawer with large tap targets; desktop
  nav unchanged. Sticky header, smaller mobile title/padding, 16px mobile
  inputs (no iOS zoom), 44px buttons, form grids collapse to 1 column,
  flex rows wrap, fixed w-80 forms capped at max-w-80, data tables scroll
  sideways inside their wrapper (min-width 540px on mobile) instead of
  squeezing, long emails/URLs wrap, no page-level horizontal scroll.
- types:check + build pass locally and on server; redeployed frontend
  only to /www/go/sms.softcents.com (127.0.0.1:18080), sms-go restarted;
  preview /login + /pricing 200, live PHP 200 untouched. No GitHub push
  (final batch rule).

## 2026-12-18 night — old-panel menu + design parity
- Grouped black sidebar menu mirroring PHP admin/sp/ssp/users sidebars
  (all previously menu-hidden pages now findable), legacy colours
  (#4876FF active, #ecf1f9 background), icons, balance header; mobile
  drawer kept responsive.
- Added /admin/roles Roles & Permissions page + test.
- Preview redeployed + test-DB migrations; 4 preview logins verified.

## 2026-12-18 late night — partial granularity + role check
- Role E2E 76/76 (admin/SP/SSP/user); superadmin downline bug fixed.
- Uploads (avatar/logo/favicon), currency display conversion,
  billing show/print/filter, admin user ops, scheduled SMS,
  campaign cancel, advanced/profit reports, cron page,
  developer-options secret, download zip-on-the-fly.
- 112 tests pass; test-app redeploy; live untouched; no GitHub push.

## 2026-12-19 — A-to-Z data migration rehearsal
- Fresh live dump -> copy DB (41 tables, 10,086 rows) -> Go-schema import
  rehearsal reconciled exact: users/balances (12,245,835 paisa, 0 mismatch),
  SMS history, transactions, recharges, subscriptions, sender IDs,
  contacts/groups, API keys, notifications, CMS, options, failed jobs.
  Dedupe notes: contacts/sender IDs duplicates, 7 duplicate client_id
  suffixed, 182 ownerless sender IDs to superadmin. No NID/KYC in live
  schema. Uploads rehearsal 264 files sha256-verified, DB paths 15/15.
- New migration 190110 legacy-import columns (country, contact_messages,
  history detail) deployed to test app. Live untouched, no switch yet —
  awaiting Sophia's final permission (backup/rollback/queue-drain ready).

## 2026-12-19 — live online payment checkout (PipraPay)
- SoftCents E-Pay (PipraPay) hosted checkout wired live: checkout
  redirect, provider-verified webhook + browser return, exactly-once
  credit, amount checked against stored payable, CSRF-exempt webhook
  routes. Manual bKash unchanged; SSLCommerz remains inactive sandbox.
- Verified with read-only provider verification + fake-provider tests;
  no real transaction made. Deployed with backup/rollback ready.

## 2026-12-19 — Mobile responsive + quick-SMS fix
- Phones (<=767px): all data tables become label/value cards, compact
  filter bars, 2-column action/KPI grids, fitting modals, responsive
  docs/invoice/payment pages; desktop unchanged. 977-check mobile
  audit (admin/SP/SSP/customer x 360/390/430) clean.
- Fixed imported gateway params env: marker disabling every gateway
  row (web quick-SMS could not send; balance poll errored). One
  authorized test SMS to Sophia's number accepted by provider.
- Fixed quick-SMS default sender: "Non-Masking" label was sent as
  sender ID and rejected by the live gateway (500, no SMS). Default
  is now the user's approved sender (is_default first) across web,
  API and compat sends; senderless accounts get a clear error.
  Verified live: one test SMS to Sophia's number sent, 35 paisa
  debited once; API balance check OK.

## 2026-12-19 — API Key / Documentation / Homepage old-panel restore
- Api Key & Secret page back to old design (client ID/secret, Re-Generate, Documention button, API sample); docs page back to old hero+TOC+cards design; homepage back to old banner/feature/services/FAQ/pricing/testimonial sections with live manage-pages content. Deployed live, screenshots verified desktop+mobile.
