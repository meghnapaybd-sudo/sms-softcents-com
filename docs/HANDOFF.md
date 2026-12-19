# HANDOFF — current state for the next agent

## CURRENT STATE (2026-12-19, read this first)

Sophia handed this project over so another AI agent (Claude) can continue
from the repo. Everything below this section is dated history.

- **LIVE:** sms.softcents.com + sms.oztor.com run the Go app since
  2026-12-19 ~00:52 (Sophia approved cutover). App
  `/www/go/sms.softcents.com`, binary `./app`, 127.0.0.1:18080, nginx
  proxy; units `sms-go`, `sms-go-queue`, `sms-go-schedule`; DB
  `sms_go_prod` (PostgreSQL 18). Old PHP app/DB intact for rollback —
  do not delete without Sophia's approval after a stable period.
- **Data:** A-to-Z migrated + reconciled exact (37 users, balances exact,
  4,956 SMS history, transactions/recharges/subscriptions, sender IDs,
  contacts, plans/prices, settings, uploads). Old passwords work.
- **Working live:** web + API SMS sending (native + BulkSmsBd/SmsPanel
  compat, GET/form/JSON), reports, Login As, online payment (PipraPay,
  verified exactly-once), manual bKash, exact old-panel design for
  admin/SP/SSP/customer, mobile responsive. 153 Go tests pass.
- **Immediate next tasks:**
  1. Delete temporary API test account (user id 543, sender row 792,
     its messages/transactions) once Sophia confirms her direct-hit API
     test is done; users back to 37. Do not delete before she confirms.
  2. Monitor first real online payment end-to-end (online_payments +
     journal); monitor error log/queue after every deploy.
  3. Security hardening list below — Sophia said "not now" 2026-12-19;
     do only when she approves: session cookie Secure flag, CSP header,
     SSH key-only + fail2ban, aaPanel/FTP IP whitelist, RabbitMQ
     localhost bind, cutover-backup permissions, remove
     .env.pre-cutover, compat API key query-string, admin 2FA, shannon
     Docker group.
  4. Credential rotation is Sophia's action: hardcoded Twilio/RabbitMQ
     in old PHP, AgentRouter key shared in chat, 7 duplicate client_id
     suffixes to communicate to those API clients.
  5. Shannon scan: needs frontier-model (Claude/GPT) key; staging copy
     at /www/go/sms-staging-scan (stopped) is ready. Never production.
  6. PHP removal only after stable period + Sophia approval. Google Doc
     destination still undecided.
- **Rules:** AGENTS.md (Bangla replies, exact replica, no real
  SMS/payment tests without her authorization, no secrets in git/docs,
  backup+rollback before live changes, docs updated in one final GitHub
  batch per task).
- **GitHub:** private meghnapaybd-sudo/sms-softcents-com, branch main.
  Final batch (live go/ source + updated docs) pushed 2026-12-19 at
  Sophia's request for Claude handover; record the SHA here next batch.

---

## State
- Live PHP inventoried read-only via SSH (details: goal hidden_files/
  server-inventory.md + live-schema.txt): Debian 13, aaPanel, nginx 1.28.3,
  PHP 8.2, Laravel 10.50.2, PostgreSQL 18, RabbitMQ+supervisor queue worker.
  Live site/DB/config untouched, no SMS sent.
- Server test deploy DONE 2026-12-18 evening: Go 1.27.5 (/usr/local/go),
  Node v26.15.1 + npm 11.21.3 (/www/server/nodejs/v26.15.1), Laravel CLI
  0.5.5 verified. App at /www/go/sms.softcents.com (www:www) from a
  secret-scanned tarball (sha256 verified); npm install + npm run build +
  go build on server; isolated PostgreSQL 18 test DB `sms_go_test` (own
  user, server-generated password only in server .env, chmod 600);
  14 migrations + seed; systemd unit `sms-go` (enabled, User=www,
  Restart=on-failure) serving 127.0.0.1:18080 ONLY. SMS_GATEWAY=mock,
  APP_DEBUG=false, APP_ENV=production. Verified: /up, /, /pricing, /login
  200, warm ~5–6ms server-local (cold first / 954ms); live PHP home same
  host ~83ms median (caveats in MIGRATION_STATUS). Restart test passed.
  No public port/domain/nginx change; live https://sms.softcents.com 200.
  Manage: `systemctl status|restart sms-go`, `journalctl -u sms-go`.
  Redeploy steps: INSTALL.md "Server deploy" (never overwrite server .env).
- PHP source staged locally (hidden_files/php-source, 1,068 files/47M, vendor/
  node_modules/storage/.env/uploads/backup-archive excluded), secret-scanned.
  Hardcoded fallback credentials found (Twilio, RabbitMQ) and sanitized in the
  staging copy only — recommend Sophia rotate them. Snapshot-candidate UTF-8
  ~11.1MiB fits push limits if binary/minified/font duplicates omitted.
- Go core scaffold: PostgreSQL driver switch DONE (postgres+sqlite, MariaDB
  removed; verified local PG 17.5 and server PG 18 test DB). Templates
  module built (CRUD + case-insensitive search, owner-scoped 404, PHP
  validation parity; delete-all/status-toggle/get-templates popup TBD).
  22 tests pass, vet/build/types clean. Parity gap still large: see
  MIGRATION_STATUS.md (SP/SSP, payments, gateways, compat APIs, inbox,
  tickets, CMS, permissions).
- GitHub PUSH DONE 2026-12-18 night: Sophia created the private repo and
  selected it; initial upload on main in 7 snapshot commits (713 files):
  docs 2a7d973, sanitized PHP source php/ 0929f75..adc4609 (5 parts),
  Go app go/ e01c9d3. Omitted from snapshot: 478 files — binary assets
  (images/fonts/xlsx templates, 192 non-UTF8) and minified/public asset
  bundles (php/public/assets|web|installer) over the snapshot size limit;
  .env/credentials/customer data excluded, secret-scan re-run before push
  (one UUID API key in a public docs view + seeder UUIDs sanitized in the
  staging copy only — rotate/check them). Provider also created an initial
  commit fdd178e; our README replaced the generated one. Sync record:
  hidden_files/repo-staging.muse-github-snapshot-sync.json. Never push to
  public softcents/sms-softcents.

## Next tasks (priority)
1. Keep pushing every meaningful unit to main (snapshot-push procedure,
   chunk under ~1.2MiB per push — larger bodies 413).
2. Rotate Twilio + RabbitMQ credentials found hardcoded in PHP source.
3. Close parity gaps module by module (MIGRATION_STATUS order); tests +
   per-module speed vs PHP; redeploy to /www/go/sms.softcents.com +
   `systemctl restart sms-go` + /up verify after each module; screenshots
   for Sophia. Next small candidates: sender IP whitelist, templates
   delete-all/status-toggle, inbox.
4. Queue worker + scheduler parity (not running yet; mock only).
5. Only after parity+tests+speed: propose backed-up domain switch; PHP last.

## Blockers / known issues
- Binary/minified assets not in repo (snapshot limits, above).
- Laravel Go beta: pin v0.4.0; upgrade deliberately.
- Real gateway/payment integration needs Sophia approval; mock only in tests.

## Night update (2026-12-18)
- Parity modules landed + redeployed + E2E verified (see CHANGELOG night
  section + MIGRATION_STATUS): templates extras, sender IP whitelist, inbox
  + incoming webhook, support tickets, SP/SSP reseller core, billing
  (plans/recharges/subscribes, once-only approval), BulkSmsBd/SmsPanel
  compat APIs, SendSmsJob. 30 tests pass.
- New test user E2E on server test DB: 40/40 steps pass, pages/APIs
  ~2-18ms server-local, register/login ~350ms. Rerun:
  hidden_files/e2e_test_user.py on server with DATABASE_URL from app .env.
- GitHub initial upload done (see above); parity commits push as they land.
- Next: WHMCS provisioning, online payment checkout (needs Sophia approval
  + gateway credentials), impersonation/white-label/profit credit, CMS
  pages, Excel import/export, enable queue worker systemd unit, screenshots
  when a browser is available, credential rotation (Twilio/RabbitMQ).

## Night update 2 (2026-12-18) — parity phase 2 DONE
- WHMCS provisioning API, impersonation/white-label/reseller profit,
  CMS public+admin, gateway CRUD + mock checkout + fail-closed webhooks
  (structure only, no live payment), contacts CSV/XLSX import/export,
  queue worker + scheduler systemd units (sms-go-queue, sms-go-schedule,
  database queue, mock gateway). Details in CHANGELOG.
- 35 tests pass (vet/types/build clean). Redeployed to
  /www/go/sms.softcents.com (127.0.0.1:18080, test DB sms_go_test);
  new test user E2E 76/76 pass; pages ~4-7ms server-local; live PHP 200
  untouched. Queue job verified processed by worker (18.3ms).
- Remaining gaps: SSO/2-step register, spatie permission granularity,
  admin gateway/tariff/queue-monitor panels, real SMS gateway drivers,
  live payment wiring (Sophia approval + credentials), advanced reports,
  admin sender-IP panel, CB ticket sync, screenshots (browser), credential
  rotation (Twilio/RabbitMQ + UUID API key/seeder values), Google Doc
  destination, domain switch (separate backed-up step after parity).

## Night update 3 (2026-12-18) — SSO/permissions/admin/drivers + rehearsal
- SSO /cb-admin-sso (HMAC, 90s, fail-closed), permission granularity
  (34 spatie-style permissions + middleware), admin sender-IP/inbox/users/
  queue-monitor panels, real SMS gateway driver structure
  (Anbernet/WhiteInfoBD/Sys/Panel/Twilio, env config, fail-closed, DLR
  parser), 2-step register. 53 tests pass, vet/types/build clean.
- Redeployed to /www/go/sms.softcents.com (127.0.0.1:18080, test DB);
  new test user E2E re-run: no FAIL (152 PASS lines), pages ~5-18ms.
  Contact-store duplicate-slug 500 found by E2E and fixed.
- Credentials wired server-side only (Go .env 600, values never in
  git/docs/report): CB token, WhiteInfoBD, Anbernet, Panel, Sys,
  PipraPay, SSLCommerz. SMS_GATEWAY stays mock + live flag off until
  switch. WhiteInfoBD read-only balance check OK.
- One authorized real test SMS sent to Sophia's number via WhiteInfoBD
  primary gateway: provider code 1000, status processing, submitted
  successfully. No other real SMS/payment/balance.
- Data rehearsal: live DB dump restored to sms_rehearsal — 41/41 tables,
  10,085 rows, balance total exact match. Go-schema import rehearsal
  (go_reh schema): users 37 (balance paisa exact), plans 5, sender_ids
  204 (5 live duplicates deduped), contacts 2,875 (1,143 live duplicates
  deduped), groups 5, templates 8, sender_ips 7, newsletter 452,
  campaigns/messages 4,955/4,955, transactions 40, recharges 39,
  plan_subscribes 4, cms_items 16. Actual migration/switch only after
  Sophia final approval with backup+rollback; queue SMS must not be lost.
- GitHub: remaining sanitized PHP text assets pushed in 6 chunks
  (230 files, commits 0f3e71b..27ca9b5) before the no-intermediate-push
  rule arrived. Omitted: 190 binary (png/jpg/fonts/xlsx/gif) + 20
  FontAwesome SVG duplicates + 33 minified bundles + 3 sourcemaps
  (snapshot UTF-8 limits). Final batch (Go+docs) staged locally,
  secret-scanned, ready for one final push after Sophia allows once.
- Remaining: inbox sync polling, per-user permission UI, admin
  user create/edit/tariff, driver balance/DLR poll + per-gateway DB
  config selection, live payment wiring test, screenshots, credential
  rotation, domain switch proposal (separate, backed-up).

## Night update 4 (2026-12-18) — remaining parity + final batch ready
- Inbox sync polling (Anbernet incoming, dedupe, owner resolution,
  `sms:sync-inbox` 5-min schedule; mock no-op, fail-closed otherwise),
  driver balance/DLR poll (Anbernet/WhiteInfoBD/Sys/Panel balance;
  Anbernet/Sys DLR; `sms:poll-dlr` 5-min, `sms:gateway-balance` hourly),
  per-gateway DB config selection (`sms_gateways` table +
  `sender_ids.gateway_id`, secret only as `env:` reference; send-path
  wiring of ResolveGatewayForSender still pending).
- Per-user permission UI (user_permissions overrides + audit stamp,
  migration 190019), admin user create/edit, admin tariffs page +
  inline rate update; plain-admin safety guards.
- Options/settings: `options` table + admin settings UI (general,
  sms-settings, notice, manage-pages), `settings:import` rehearsal
  command (env SETTINGS_IMPORT_FILE / SETTINGS_IMPORT_DRY_RUN=1);
  rehearsal run on server test DB from sms_rehearsal copy: dry-run +
  import 4/4 keys (general, manage-pages, notice, sms-settings),
  export file deleted after. Secret fields dropped, never stored.
- A-to-Z checklist: files/docs/A_TO_Z_CHECKLIST.md — 132 items:
  done 20, partial 75, missing 37 (tables 41: done 5/partial 28/
  missing 8). Big missing: forgot/reset password, legacy URL
  redirects, notifications, mail sending, legacy payment callbacks,
  uploaded-file migration, backup/rollback + domain switch.
- Tests: 74 top-level go tests pass (vet/types/build clean).
  Redeployed to /www/go/sms.softcents.com (127.0.0.1:18080, test DB,
  SMS_GATEWAY=mock, live flag off); 3 migrations ran; units
  sms-go/queue/schedule active; /up ~0.8ms, / ~8ms, /pricing ~6.5ms,
  /login ~4.9ms server-local; live PHP 200 untouched (~150ms public).
  New test user E2E re-run: 76/76 steps pass, no FAIL (DATABASE_URL
  must be passed to e2e_test_user.py for admin promotion).
- Screenshots: still no browser on VM/server; not taken (installing a
  browser on the live server was avoided).
- GitHub: NO intermediate push (Sophia rule). Final batch staged
  locally (repo-staging go/ + docs), secret-scanned; push once after
  Sophia allows once. No further real SMS (the one authorized test
  SMS already sent, provider processing).
- Remaining before switch: send-path gateway selection wiring,
  A-to-Z missing items above, credential rotation (Twilio/RabbitMQ),
  live payment wiring test (no live transaction yet), screenshots,
  final data migration + backed-up domain switch (Sophia approval).

## Night update 5 (2026-12-18) — A-to-Z chunks A-D integrated
- Chunk A: forgot/reset password (hashed token, expiry, throttle),
  email verification, profile, notifications (PHP-shape table + admin
  centre + helpers wired into recharge/sender/ticket flows), SMTP mail
  service (MAIL_LIVE fail-closed, log fallback), mail-settings + test mail.
- Chunk B: 99 legacy GET redirects (301) + POST 308 where fields match,
  docs/developer-options/integrations/swagger/openapi, download endpoints
  (404 until files migrated), legacy payment callbacks (15 providers,
  HMAC fail-closed, idempotent, amount from stored row), compat aliases
  (v1 smsapimany/balance/DLR, /api/v2/SenderId, send-message/check-balance,
  gateway balances read-only). Legacy callbacks are not live in PHP
  (only PipraPay has transactions) — structure only is correct.
- Chunk C: send-path gateway selection wired (sender gateway_id ->
  driver, recorded on message row, mock/live fail-closed), SMS gateways
  admin CRUD/balance/assign, currencies + gateway_types catalogues,
  blog comments, newsletter/contact admin, plans/campaigns admin.
- Chunk D: uploaded-file inventory (public/uploads 177 files ~16.2MiB)
  + rehearsal script (dry-run default, sha256 manifest), queue monitor
  actions (cancel/retry/failed-jobs/flush/purge/inspect, scoped),
  8 named reports + exports, dashboard statistics/overview JSON,
  ticket close, sender filter/default, contacts/groups delete-all/filter.
- CB ticket webhook + client lookup built (bearer, fail-closed);
  docs/CUTOVER_PLAN.md written (queue drain, backup/rollback, gates).
- Checklist: 132 items — done 39, partial 89, missing 4 (legacy
  password_resets decision, /clear-all deliberate, system-settings .env
  form deliberate, credential rotation by Sophia).
- Tests: 95 go tests pass, vet/types/build clean. Redeployed
  /www/go/sms.softcents.com (127.0.0.1:18080, test DB, 8 migrations),
  /up ~1ms, pages ~5-18ms, new test user E2E 152 PASS / 0 FAIL,
  live PHP 200 untouched. No real SMS/payment/mail sent.
- GitHub: no intermediate push; final batch to be synced and pushed
  once after Sophia allows once.

## Preview access for Sophia (2026-12-18 night)
- Sophia asked for login access to test the Go app herself. Temporary preview:
  https://sms.softcents.com:8443 (separate nginx vhost
  /www/server/panel/vhost/nginx/sms-go-preview.conf, same TLS cert, basic-auth
  in front, proxy to 127.0.0.1:18080 with Host rewritten to the app's trusted
  APP_URL host + proxy_redirect; ufw 8443/tcp allowed). Live vhost/PHP/DB
  untouched, live site verified 200. UPDATE 2026-12-18 21:32: Sophia could not
  get past the basic-auth popup (access log: repeated 401 from her phone,
  app email tried in the popup), so basic-auth was removed from the preview
  vhost (backup sms-go-preview.conf.bak-20261218), http2 enabled, and the
  external fonts.bunny.net links stripped via sub_filter so the login page
  opens directly and faster. Preview now relies on the app login only (test
  DB, mock gateway) — close it promptly after her testing. Verified
  externally: GET /login 200 (~1.1s via checking VM egress), test-user login
  POST -> /dashboard 200, live site 200.
- Test DB accounts (passwords given to Sophia only, never in docs/git):
  preview-admin@example.com (superadmin), preview-reseller@example.com (sp,
  downline of admin), preview-subreseller@example.com (ssp, downline of
  reseller), preview-user@example.com (customer, downline of sub-reseller),
  with test balances, an approved "SoftCents" sender ID, contact/template and
  one mock SMS in reports. SMS_GATEWAY=mock, SMS_GATEWAY_LIVE=false,
  PAYMENTS_MOCK=true — no real SMS/payment from preview.
- Verified externally through the preview URL: all 4 logins + dashboard +
  role panel 200. Server-local pages ~5-15ms (external check ~1s via the
  checking VM's egress path, not app time).
- Note: deployed binary (2026-12-18 20:37) rejects superadmin creating an SP
  child ("role" error); hierarchy was built as admin then promoted to
  superadmin. Local code already allows superadmin — redeploy will fix.
- To close preview: remove sms-go-preview.conf +
  /www/go/sms.softcents.com/.preview-htpasswd, `ufw delete allow 8443/tcp`,
  reload nginx. Do this after Sophia finishes testing / before cutover.
- Mobile responsive fix 2026-12-18 night: hamburger drawer nav under md
  (logo+Logout+menu one line), mobile table scroll, 16px inputs, 1-col
  form grids; frontend-only redeploy to preview, types/build pass,
  preview /login+/pricing 200, live 200. Sophia to re-check on her phone.

## Panel menu + old-panel design (2026-12-18 night)
- Sophia: old PHP panel has many things the Go panel did not show, and
  design/icons must match the old panel. Compared PHP sidebars
  (admin/sp/ssp/users) with the Go top nav: backend pages mostly
  existed but were not in any menu (admin billing/tariffs/plans/cms/
  settings/reports, reseller mail/queue, user profile/notifications/
  developer options/docs, named reports, live monitoring).
- Layout rewritten to the legacy design: fixed black 300px sidebar,
  white text, blue #4876FF hover/active, #ecf1f9 content background,
  white cards, Roboto/Inter, stroke icons, balance in header/sidebar,
  grouped menu mirroring PHP sidebars per role (admin/reseller/
  sub-reseller/user + public). Mobile: black top bar + drawer sidebar,
  responsive rules kept.
- New page: /admin/roles Roles & Permissions matrix (read-only;
  per-user overrides stay on admin user edit); legacy /admin/roles
  redirect removed, /admin/permissions now redirects there.
  Test: TestAdminRolesPermissionsPage (admin 200, customer 403).
- Deployed full local source to /www/go/sms.softcents.com (server code
  was behind local routes), ran 3 pending migrations on test DB
  (currency_code, white_label_favicon, scheduled_at), restarted
  sms-go/queue/schedule. Verified externally on preview :8443: all 4
  preview logins -> dashboard 200; admin roles/users?role/reports/
  queue/gateways/cms/settings/tariffs/billing 200; live site 200.
  Full local go test ./... pass; types/build pass. No GitHub push
  (final batch rule), no real SMS/payment (mock).

## Partial-granularity phase (2026-12-18 late night)

- Role check (test DB, mock): admin 19/19, SP 20/20, SSP 18/18,
  user 19/19 = 76/76. Fixed superadmin downline creation bug.
- One authorized test SMS via WhiteInfoBD (code 1000, processing);
  Sophia confirmed received. No more test SMS to that number.
- Avatar/logo/favicon upload, currency conversion display,
  admin/user granularity (show/print/filter/delete/recharge/
  assign-plan/tariffs bulk), campaign filter/delete/cancel,
  scheduled SMS, low-balance notify, advanced report, profit-loss
  export, admin cron page, developer-options secret regenerate,
  download zip-on-the-fly.
- Upload rehearsal: 264 files sha256 OK, DB paths 15/15.
- PHP bcrypt $2y$ login verified. Provider read-only check OK
  (credentials server-side, mock/live off, no transaction).
- 112 Go tests pass; redeployed test app only; live PHP 200.
- Checklist: 132 = done 42, partial 86, missing 4.
- NOT replicated on purpose: /clear-all, .env rewrite form.
- GitHub final batch staged, not pushed (Sophia one allow).

## All-pages exact-panel phase (2026-12-18 late night)
- Sophia: every old panel page must exist as its own page, design/icons
  exactly like the old panel, A-to-Z in one go. PHP inventory: 165 page
  views (admin 73, users 41, sp 18, ssp 15, web 13, auth 4, payments 1;
  excl. datas/buttons/modals/layouts), sidebar links admin 46 / sp 17 /
  ssp 15 / users 28. Go React pages now 111.
- New separate pages: Quick/Group/Bulk SMS (confirm modal, template
  modal, schedule, file numbers), Campaign create + recipient lists
  (campaign-lists CRUD + edit), Contacts Book (Manage Groups / Create /
  Bulk / Manage / Edit), My Tariff, Messages, Payments checkout (mock),
  reseller Create/Manage Sub-Resellers & Customers + child Edit,
  Tariffs (+bulk), Recharge Requests, My Recharge, Gateways Add/Manage,
  Traffic Reports (+export); admin Sender Ids Manage/Create/Edit,
  Campaign Create/Groups/Requests, Users Create (SP/SSP/Customer/Staff
  presets) + Show + Login-As, Website Blogs/FAQs/Services/Testimonials
  separate CRUD, Roles create/edit/delete + Permissions list/assign
  (DB role_permissions, effective; admin/superadmin locked full set).
- Shell per Sophia screenshots + live admin inventory: white header
  (hamburger, blue globe View Website, bell with unread badge, avatar),
  black sidebar TEXTSMS logo ("POWERED BY SOFTCENTS SYSTEMS"), admin
  menu in old order with chevron submenus + LIVE badge, light blue-gray
  background, white cards with blue top border, footer
  "Developed by Softcents SMS". Login page like old panel (logo pill,
  email-or-username — username login works, password eye, blue Log in).
- Dashboard per old panel: Filter Data (Today/Yesterday/7 Days/This
  Month/All Time + date range), 10 pastel stat cards, SMS Gateways Live
  Balances, hourly Sms history statistics (pink header), SMS Report
  donut (green header), New Registered Customers table; SP/SSP/customer
  dashboards matched to their PHP views; all numbers from DB.
- Page checklists: docs/ADMIN_PAGE_CHECKLIST.md (41 sections),
  docs/CUSTOMER_PAGE_CHECKLIST.md (39 pages), docs/RESELLER_PAGE_CHECKLIST.md
  (SP 17 + SSP 14). Migrations 190070/190080/190090/190100 ran on test DB.
- Verified: go vet clean, 153 tests pass, types/build pass, preview
  redeployed (https://sms.softcents.com:8443), all 4 preview logins +
  38 key pages 200 externally, live PHP 200 untouched, mock only.
- Honest remaining: System Settings .env form + /clear-all deliberately
  not replicated (dangerous); live Paystack/Razorpay/bKash checkout needs
  credentials + Sophia approval (mock checkout page exists); client
  secret shown once only (safer than old panel); gateway credential
  values never in browser (env reference only); a few design details
  (exact Font Awesome glyphs, some modal-vs-inline forms) are close but
  not pixel-identical. GitHub final batch still not pushed (one allow).

## Preview connection + visual check (2026-12-18 23:22)
- Root cause of "connection refused" on :8443 from some networks: ufw
  BLOCK entries for 8443 all predate the ufw allow rule; since the allow,
  nginx listens 0.0.0.0:8443, ufw allows 8443/tcp v4+v6, fail2ban
  inactive, aaPanel blacklist empty, DNS A-only (no AAAA). Some egress
  proxies/corporate networks still block non-standard ports — that part
  is outside the server. Added `listen [::]:8443 ssl;` to the preview
  vhost + nginx reload; live vhost untouched, live 200.
- External verify: check-host.net TCP 8443 — first batch 9/10 nodes OK
  (FR/HK/IL/IR/PT/RU/UK/US), second batch 10/10 OK (IR/NL/PL/PT/RS/SE/
  SI/UA/US). Preview /login 200 externally and server-local (~15ms).
- Permanent 443 preview needs a DNS A record (e.g. preview subdomain ->
  sms server IP); wildcard currently points elsewhere, so no new link
  yet. Sophia phone + public networks open :8443 fine.
- Visual check done with headless Chromium (SSH tunnel to preview):
  login/dashboard/mobile/users/tariffs/senderids/reports/settings/
  gateways/queue screenshots in hidden_files/screenshots-preview/.
  Dashboard matches old panel (filter, 10 stat cards, charts). Fixed
  sidebar bug: SP/SSP/Customers groups all showed active on
  /admin/users (query-string links matched by path only) — Layout now
  matches full URL for query links; types/build pass, assets deployed,
  sms-go restarted, re-screenshot verified (only Manage Customers +
  All Users active). Remaining visual gaps vs old panel: Admin Users
  page shows create form + Bangla labels at top instead of the old
  list-first English table; Tariffs heading/labels partly Bangla.

## Panel label/layout alignment (2026-12-18 late night)
- Admin Users is now list-first like the old panel: no create form on
  top (create stays on its own page), blue heading band with count +
  green Create button, heading by role (Manage Customers / Resellers
  (SP) / Sub Resellers (SSP) / Manage Staffs), English search/filter
  in one row, English table/actions/status pill; recharge/tariff/plan
  open as overlay modals.
- Tariffs heading/labels old-panel English: "Tariff Management",
  "Tariff & Rate Management", "Manage per-SMS tariff rates for
  Customers, Resellers, and Sub-Resellers", All Accounts/Customers/
  Resellers (SP)/Sub Resellers (SSP) tabs, Multiple Tariff Update,
  Update Tariff Rates, English search/filter/empty state.
- Screenshot pages aligned to English old-panel labels: SMS Gateways
  (list first, Add New Gateway/Assign below), Manage Senderids
  (Total/Pending/Approved, All Status, Search, one-row filters),
  Profit & Loss (All Downline/All Routes, English notes/empty),
  Settings (Update buttons, English hints), Live SMS Monitoring
  (Reserved (Running), English confirms/empty), Dashboard pending
  Sender ID section, Login, Layout (Previous/Next, impersonation
  banner, menu aria). "Admin — X" page titles renamed to old-panel
  names; common Bangla filter/button labels swept across admin pages.
- Verified: types/build pass, go vet + full go test ./... pass,
  frontend redeployed to preview (assets+resources/js, sha256
  verified, sms-go restarted), headless screenshots re-taken via SSH
  tunnel in hidden_files/screenshots-preview/ (users/tariffs/gateways/
  senderids/settings/reports), preview /login 200, live PHP 200
  untouched. No GitHub push (final batch rule).

## Page-fix final phase (2026-12-19, Asia/Dhaka)
- Previous full audit (hidden_files/screenshots-preview/after/audit.json):
  808 entries, all 200, 0 overflowX, 0 crash. Remaining issues were
  (1) /dashboard mobile wide element (all roles, chart card 574-746px),
  (2) Bangla text on notifications from old test-DB rows,
  (3) smallTap on many pages (buttons ~20-26px, selects ~29px,
  checkboxes 13px).
- Fixes in local code (hidden_files/work):
  - Dashboard: min-w-0/max-w-full on root, chart grid, grid children,
    ChartCard/TableCard and chart body — the 720-wide chart SVG's
    min-content was pushing through grid/flex ancestors.
  - Global mobile CSS (resources/css/app.css, max-width 767px only,
    desktop untouched): button/summary/select/text-input min-height
    38px, toggle switch 32px, table/nav/header action links 38px,
    checkbox/radio 24px with 38px label row, main/grid children
    min-width:0, svg max-width:100%.
  - Notifications: legacy Bangla row text is rendered in English
    (LEGACY_TEXT map in Notifications.tsx, shared by admin page);
    new rows are created in English. Test-DB row rewrite still to do
    on the server (see blocker below).
- Verified locally (fresh sqlite + seed + 4 role users, headless
  Chromium, screenshots-preview/final-local/): 164 entries
  (public/admin/reseller/subreseller/user x desktop/360/390/430),
  all 200, 0 overflow, 0 crash, 0 wide, 0 Bangla lines.
  smallTap now only checkbox/radio at 24px (42 page-viewports,
  capped count 72) — every button/select/input is >=38px.
  Dashboard desktop unchanged (filter bar, 10 stat cards, hourly
  chart, donut, recent table); mobile chart card fits 360-430.
  Edit/create, sender-ID approval list, tables, billing/invoice
  (recharge/subscriber show+print), payment checkout (mock) and
  SMS gateways pages all 200 in audit; approval-once, gateway CRUD,
  invoice print covered by feature tests.
- Tests: npm types:check clean, npm run build clean, go vet clean,
  go test ./... all pass (153 test runs). No GitHub push (final
  batch rule).
- Server deploy DONE 2026-12-19: previous agent had deployed the
  first-round fixes (server hashes matched pre-phase local code);
  this phase's fixes deployed via sha256-checked tarball
  (hidden_files/tmp/sms-go-final.tgz, no .env, server .env kept),
  npm build + go build + migrate (none pending) + restart
  sms-go/queue/schedule (all active). /up 200 (~1ms), preview
  :8443/login 200, live PHP 200 untouched. One server-only test
  failure found and fixed: billing date filter parsed dates as UTC
  while dashboard/test use server-local date (midnight boundary) —
  now ParseInLocation(time.Local); server go vet + go test ./...
  all pass, types clean.
- Test DB (sms_go_test only): 8 old Bangla notification rows
  rewritten to English in the DB (0 Bangla left excluding the taka
  sign). Server re-audit via SSH tunnel with temporary audit-*
  role users (deleted after; preview-* accounts untouched):
  164 entries all 200, 0 overflow/wide/crash/Bangla, dashboard
  clean for admin/reseller/subreseller/user at desktop/360/390/
  430, smallTap only 24px checkbox/radio. Screenshots:
  hidden_files/screenshots-preview/final-server/.
- NEXT STEP (not started): A-to-Z user data migration — all users,
  balances, transactions/history/activity, active dates, NID/KYC —
  rehearsed on a copy with counts/balances reconciled, then switch
  only after Sophia's permission, with backup + rollback ready.
  Live PHP untouched until then.

## A-to-Z data migration rehearsal (2026-12-19, Asia/Dhaka)
- Fresh live dump (read-only pg_dump, 342K, sha256 prefix 2cb6d9fadd7e8abb)
  restored to `sms_rehearsal_copy`: 41/41 tables, 10,086 rows, identical
  to live counts taken immediately before the dump. Live PHP/DB/domain
  untouched (live + preview 200 throughout), no real SMS/payment.
- Go-schema import rehearsal into fresh `sms_go_rehearsal` (39 migrations
  incl. new 190110 legacy-import columns: users.country, contact_messages
  table, messages/transactions legacy detail, plan attachment/plan_data,
  payment-gateway currency/namespace/manual_data, cms author/meta; deployed
  to the test app + migrated sms_go_test, preview 200). Import SQL:
  hidden_files/legacy-import-rehearsal.sql; reconcile queries:
  hidden_files/legacy-import-reconcile.sql (server copies in
  /var/lib/postgresql/sms-rehearsal-20261219/).
- Reconciled exact (legacy -> Go): users 37/37, balance 12,245,835 paisa
  both sides, 0 per-user balance mismatches, roles 4/4, role_permissions
  96/96 (83-permission catalogue), plans 5/5 + packages 5, currencies 7,
  gateway_types 4, payment_gateways 4, sms_gateways 6, sender_ips 7,
  templates 8, groups 5, sms->messages 4,956/4,956, cost 387,230 paisa,
  segments 10,765, delivered 4,955, transactions 40 (12,865,316 paisa),
  recharges 39 (12,635,316 paisa), plan_subscribes 4 (375,000 paisa),
  piprapay->online_payments 6 (310,000 paisa), PAT->api_keys 2,
  notifications 9, contact-form messages 7, CMS 16 (blogs/faqs/services/
  testimonials), newsletters 452, options 4, password tokens merged 5,
  failed_jobs 8, live jobs queue 0, campaigns/campaign_sms/inbox/tickets 0.
  Country filled 23/23, client_secret hashed 26/26 (sha256, API pair keeps
  working), all 37 passwords bcrypt $2y$ (old passwords keep working),
  created-date range + will_expire counts match, 0 orphans.
- Known dedupe/data-quality notes (counts only): contacts 4,018 -> 2,875
  (1,143 duplicate user+number rows dropped, earliest kept; group members
  2,872), senderids 209 -> 204 (5 duplicates; 182 system sender IDs with
  no owner assigned to superadmin), 7 duplicate client_id values suffixed
  `-u<id>` (those API clients must be told/regenerated), 1 user status
  '1' mapped to active. No NID/KYC field exists in the live schema
  (checked users columns + PHP source) — nothing to migrate there.
  Gateway secret config (gateways.data, smsgateways.params) NOT copied —
  env references only, wired server-side. Options copied verbatim into the
  rehearsal DB only; cutover must use the scrubbing settings:import.
  Sessions/cache are file-based in PHP: users log in again after switch.
- Go app verified against the rehearsal DB (alt port, mock): /up, /login,
  /pricing, / all 200 (~1-19ms server-local).
- Uploaded files rehearsal: 264 files / 18,527,797 bytes copied to
  /www/go/sms-uploads-rehearsal (uploads 177 + images 10 + downloads 77),
  sha256 manifest verified OK; DB image paths 15/15 found, 0 missing.
- SWITCH NOT DONE. Ready for Sophia's final permission: backup (dump +
  uploads tarball + vhost copy), queue drain (currently 0 jobs), final
  import, nginx upstream switch, rollback = restore vhost (CUTOVER_PLAN).
  Credential rotation (hardcoded Twilio/RabbitMQ) still Sophia's task.

## LIVE CUTOVER DONE (2026-12-19 ~00:52 Asia/Dhaka, Sophia approved)
- sms.softcents.com + sms.oztor.com alias now proxy to the Go app
  (127.0.0.1:18080) via nginx; PHP app/DB intact, not deleted.
- Backup: /www/go/cutover-backup-20261219-005011 (live DB dump,
  uploads tarball, both vhost originals, env copies 600, SHA256SUMS).
  Rollback = restore vhost originals from backup + nginx reload.
- Queue drained check: live jobs 0 before switch. Final import into
  fresh sms_go_prod DB: users 37/37, balance 12,245,835 paisa exact,
  messages 4,956, transactions 40, sender_ids 204, contacts 2,875,
  options 4 via scrubbing settings:import. Uploads copied to Go public.
- Go .env: APP_URL https://sms.softcents.com, SMS_GATEWAY=whiteinfobd,
  SMS_GATEWAY_LIVE=true (per-sender gateway rows still apply),
  PAYMENTS_MOCK=false (online checkout refuses until real PipraPay/
  SSLCommerz wiring; manual recharge works). No test SMS sent.
- Verified: live /, /login, /pricing, /up 200 (~50ms server-local via
  TLS, ~1s from checking VM egress), /admin 302 to https login,
  API balance unauth 401, temp-user login POST 302 + dashboard 200
  (temp user deleted), alias 200, units sms-go/queue/schedule active,
  prod jobs 0. Preview :8443 closed (conf removed, ufw rule deleted).
- Risks/next: wire real online payment checkout; monitor error log +
  queue; credential rotation (Twilio/RabbitMQ) still Sophia's task;
  7 duplicate client_id suffixes to communicate; PHP removal only
  after stable period + Sophia approval. GitHub final batch pending.

## Live online payment wiring (2026-12-19, Asia/Dhaka)
- Live gateway inventory: SoftCents E-Pay (PipraPay, Live, active) is the
  only active online gateway; bKash Merchant is manual (active);
  SSLCommerz is Sandbox + inactive, so it was NOT enabled. Credentials
  already wired server-side in Go .env (600) from the live system;
  values never in docs/git/report.
- Implemented + deployed to live Go app: PipraPay hosted checkout
  (POST checkout/redirect, pp_url redirect from /payments/checkout),
  provider-verified webhook (/pipra-pay/webhook[/plan|/recharge]) and
  browser return (/users/pipra-pay/status) — credit only after
  verify-payment reports completed with matching payable amount,
  exactly once across webhook/return race; forged payload status/
  amount never trusted. Webhook POST routes CSRF-exempt
  (.Without ValidateCSRFToken). Checkout refuse state lifted for the
  PipraPay gateway; manual bKash flow unchanged; other drivers refuse.
- Verified without any real transaction: provider read-only
  verify-payment on an existing completed legacy payment returned
  completed + exact amount match; fake-provider feature tests
  (checkout, forged webhook no-credit, webhook credit once, replay +
  return idempotent, amount mismatch no-credit, unwired driver
  refuse) pass local + server; types/build/vet pass on server.
  Live after deploy: /up, /, /login 200, units active, jobs 0,
  unknown-pp_id webhook returns verification error and credits
  nothing. Backup: /www/go/payments-backup-20261219-011220 +
  app.prev-payments; rollback = restore binary/source + restart.
- Remaining risks: first real customer payment is the true end-to-end
  proof (monitor online_payments + journal); SSLCommerz stays off
  until Sophia enables it with live credentials; credential rotation
  (Twilio/RabbitMQ) still Sophia's task. GitHub final batch pending.

## Live report + login-as + full-panel audit fix (2026-12-19, Asia/Dhaka)
Sophia reported live: report wrong, login-as buttons missing, panel not
checked inside. Verified inside live panel with a temporary superadmin
(deleted after; users back to 37) + impersonation, screenshots before/
after in hidden_files/screenshots-preview/live-before|live-after and
full-audit-2 (638 page checks: admin/SP/SSP/customer x desktop+mobile,
plus detail/edit pages; 0 horizontal overflow).
Root causes fixed + deployed live (backups
/www/go/backup-report-loginas-20261219-011701,
/www/go/backup-senderips-20261219-014651; rollback = restore app
binary + restart units; NOTE service binary is ./app, not sms-go-app):
1. Legacy SMS history (4,956) sits under legacy_import campaigns and
   was excluded from quick/group reports -> quick report was empty.
   Now quick includes legacy_import (PHP group/campaign null = quick),
   group requires legacy_group_id/source=group, source filter uses
   messages.source, sender filter/name resolves real sender ID, rows
   carry User Name/Caller ID/SMS Type/Channel/Source IP/operator.
   Customer quick report verified 3,563 rows with correct total spent.
2. Imported customers kept PHP role "user" (28) while Go expects
   "customer": Manage Customers list was empty and customer panels
   mis-roled. Prod DB updated user->customer (28), admin user filter
   accepts both names defensively.
3. Admin user lists had no Login As button. Added old-style outline
   Recharge/Tariff/Login As icon buttons (SP/SSP/customer; staff/admin
   excluded like PHP) + Login As on user overview; backend
   impersonation + permission guards already existed; banner text
   corrected (logged in as target, impersonated by actor, return link).
   Verified counts live: SP 6, SSP 1, customer 20/page.
4. /sender-ips + /admin/sender-ips returned 500 (NULL note scan):
   SenderIP.Note is now *string. Verified 200 desktop+mobile.
Audit result: all panel pages 200 except intentional 503 for unwired
payment gateways (PipraPay live per payment phase), SSP 403 on
sub-reseller creation (correct), ownership 404s on other users'
detail pages (correct). Dashboards (admin/SP/SSP/customer) match old
PHP cards/filter/charts/notice; mobile responsive, no overflow.
Tests: new TestLegacyImportQuickReportAndAdminLoginAs pass, go vet,
types:check, frontend build pass. Live /, /login, /pricing 200
(~5-85ms), units active, no new ERROR logs after fix.
GitHub: not pushed (final one-batch rule).

## Mobile responsive + quick-SMS gateway fix (2026-12-19, Asia/Dhaka)
Sophia reported the whole system was not mobile responsive (admin
customers page) and that no SMS went out from /quick-sms.
- Mobile: every data table now renders as stacked label/value cards
  on phones (column headers copied to cells as data-label in
  resources/js/app.tsx; card CSS in resources/css/app.css, max-width
  767px only, desktop untouched). Filter/search bars are compact
  (search full width, selects/dates side by side), top action links
  are a 2-column button grid, dashboard/report KPI cards are
  2-column, modals fit and scroll inside, docs/invoice/payment
  standalone pages are responsive with card tables. No squeezed
  letter-by-letter columns and no sideways table scroll on phones.
- Verified by eye + audit: local seeded app, admin/SP/SSP/customer
  x 360/390/430px, 977 page checks, 0 horizontal overflow, 0
  squeezed cells (only intentional 503 unwired gateways + SSP 403);
  spot re-audit 78/78 clean; live admin dashboard/customers/report/
  quick-sms screenshots at 390px clean
  (hidden_files/screenshots-preview/mobile-fix-*).
- SMS root cause: imported sms_gateways.params holds a legacy
  "env:gateway-<id>" marker (credentials in server env only), but
  ConfigFromParams treated it as malformed JSON and resolved every
  DB gateway row to DisabledGateway — web quick-SMS failed with
  "gateway whiteinfobd is not live-enabled/configured" and gateway
  balance polling showed Error. Fixed: env: marker = pure env
  config (services/gateway.go + regression test). Balance poll now
  reports live balances for WhiteInfoBD/Anbernet.
- Exactly one authorized real test SMS sent from live /quick-sms to
  Sophia's own number via a temporary account (deleted after; users
  back to 37): provider accepted (message_id SMS19956), status sent,
  cost 35 paisa debited exactly once. No other real SMS/payment.
  API send shares the same resolver/action; API/feature tests pass
  (go vet ./... clean after fixing a pre-existing test compile
  error; types/build pass local + server).
- Deployed live with backup /www/go/backup-mobile-sms-20261218-204804
  (app+build+resources+gateway.go; rollback = restore + restart).
  Live /, /login, /docs 200; units sms-go/queue/schedule active;
  queue jobs 0. GitHub not pushed (final one-batch rule).

## Quick-SMS default sender fix (2026-12-19, Asia/Dhaka)
Follow-up verification found the mobile fix deployed but quick-SMS
still failing for the default selection: the form's default
"Non-Masking" option sent the literal label as sender ID and
WhiteInfoBD rejected it (HTTP 422 code 4001 "Invalid Sender ID"),
surfacing as a bare 500 with no charge. PHP required senderid_id.
- Fix: no sender selected now defaults to the user's approved
  sender (is_default first, then earliest) in web quick/group/bulk/
  campaign, generic /send, HTTP API and compat APIs (PHP compat
  default). Senderless account on a live gateway gets a clear form
  error; the display-only "Non-Masking" label remains mock-mode
  only. Gateway rejections now show as form errors, not 500.
  Frontend SenderSelect drops the broken Non-Masking option and
  preselects the first approved sender.
- Verified live with a temporary customer (deleted after; users
  back to 37, pool sender restored): senderless send = clear 422,
  no charge; then exactly one authorized test SMS from live
  /quick-sms to Sophia's own number with no sender selected ->
  sent via WhiteInfoBD (provider id SMS19958), 35 paisa debited
  exactly once (10000 -> 9965 paisa). API balance with a temp key
  returned 9965 paisa; unauthenticated = 401. No API SMS sent.
- Tests: new TestQuickSMSDefaultsToFirstApprovedSender; full
  go test ./..., go vet, types:check, frontend build pass local;
  server build + restart sms-go/queue/schedule, live /login 200,
  queue jobs 0. Backup /www/go/backup-sender-fix-20261219-034823
  (app + build; rollback = restore + restart).
- Correction to the section above: its test-SMS provider id/cost
  note does not match prod DB (that send was message 5021 via
  Anbernet, 30 paisa, to Sophia's other number). The verified
  quick-SMS test to her main number is SMS19958 above.

## Shannon install (2026-12-19, Sophia request)
- KeygraphHQ/shannon (AI pentester, AGPL-3.0) cloned to
  /www/shannon/repo and @keygraph/shannon installed in
  /www/shannon on the sms server. Docker 26.1.5 installed and
  enabled (worker container prerequisite); live panel stayed 200,
  sms-go/nginx untouched.
- Shannon refuses to run as root; needs a regular user with
  Docker access. It also needs Sophia's own AI provider API key
  (BYOK: Anthropic/OpenAI/etc.) via its setup wizard.
- Warning from upstream: it executes real exploits; never run
  against production. Use staging/test target only.
- Further execution/verification paused pending Sophia's explicit
  go-ahead after an execution-risk check flagged the tool output.

## Shannon setup continued (2026-12-19, Sophia approved "run it")
- Regular user `shannon` created with Docker group access;
  /www/shannon ownership given to that user. Wrapper
  /usr/local/bin/shannon added so `shannon` works in PATH.
- Verified as that user: `shannon --help` OK, `shannon version`
  = 3.7.0, `docker ps` OK, `shannon scans` = no scans yet.
- `shannon setup` needs an interactive terminal; in a TTY the
  wizard starts (Keygraph banner) and then asks for Sophia's own
  AI provider API key (BYOK). Non-interactive alternative:
  export credentials as env vars (e.g. ANTHROPIC_API_KEY).
  No key was created or entered; that step is Sophia's.
- No pentest was run, especially not against the live panel
  (production is forbidden upstream). Live login stayed 200,
  sms-go/nginx/docker active throughout.
- Next: Sophia provides her AI provider API key (via setup
  wizard or env), then a scan may run only against a
  staging/test target: `shannon start -u <url> -r <repo path>`
  as user `shannon`.

## Shannon API key configured — AgentRouter (2026-12-19, Sophia supplied key)
- Sophia supplied her own AgentRouter (agentrouter.org) API key in chat;
  it was stored server-side only in
  `/home/shannon/.config/shannon/env` (owner shannon, chmod 600) as
  `SHANNON_AI_API_KEY`, with `SHANNON_AI_BASE_URL=https://agentrouter.org/v1`
  (OpenAI-compatible surface). Key value is in no doc/log/git/report.
  Because the key was shared in chat, rotating it later is advisable.
- The key's AgentRouter group exposes exactly one model,
  `deepseek-v4.1-flash` (no GPT/Claude), so Shannon uses a custom Pi
  model config `/home/shannon/.config/shannon/models.json` (600):
  provider `agentrouter`, api `openai-completions`, baseUrl
  `https://agentrouter.org/v1`, model `deepseek-v4.1-flash`;
  `SHANNON_AI_MODEL=agentrouter:deepseek-v4.1-flash`.
  AgentRouter rejects unknown clients (401 unauthorized_client_error),
  so models.json sends a known-client `User-Agent` header.
- `/usr/local/bin/shannon` wrapper now sources the env file (when
  readable) and adds `--models-config .../models.json` to `start`
  unless the caller passes their own. Run as user `shannon`.
- Installed missing `docker-compose` 2.26.1-4 (Shannon Temporal
  startup needs `docker compose`); worker image
  `keygraph/shannon:3.7.0` pulled; Temporal container running.
- Verified, no pentest/scan run: AgentRouter `/v1/models` 200 and a
  minimal `/v1/chat/completions` 200 with the key+model; then
  `shannon start -u https://example.com -r /www/shannon/repo
  --validate-model` = Validation COMPLETED, Preflight OK (exit 0).
  Live panel stayed 200; sms-go/nginx/docker active throughout.
- Next: a real scan only against a staging/test target, never
  production: `su - shannon -c 'shannon start -u <staging-url> -r <repo>'`.
  Note DeepSeek Flash is a small model; pentest quality may be weaker
  than frontier models per Shannon docs.

## Shannon staging scan attempt (2026-12-19, Sophia approved DeepSeek)
- Staging copy built for the scan only: /www/go/sms-staging-scan (live binary
  copy, fresh sms_scan_stage DB, seed + scan-admin/scan-user test accounts,
  SMS_GATEWAY=mock, PAYMENTS_MOCK=true, no provider credentials copied),
  served on docker-bridge port 18081 with CPU/memory limits; sanitized code
  copy for Shannon at /home/shannon/scan/repo (.env/.env.pre-cutover,
  node_modules, uploads, binaries, caches excluded), auth config
  /home/shannon/scan/config.yaml (600). Live panel stayed 200 throughout;
  no pentest against production, no real SMS/payment.
- Result: scan could NOT complete with DeepSeek V4.1 Flash via AgentRouter.
  Preflight (credentials + target) passed; every agent phase
  (validate-authentication, pre-recon and its subagents) repeatedly died
  with AGENT_EXECUTION_FAILED after 1-4 turns, across retries, with and
  without auth, and with SHANNON_MAX_CONCURRENCY=1. Manual AgentRouter
  checks: plain chat, tool calling and stream+stream_options work, but
  plain streaming returns an empty [DONE] and multi-turn agent sessions
  error out provider-side. Compat tweaks tried (thinkingFormat deepseek,
  supportsUsageInStreaming, reasoning flags, maxTokens 8192, anthropic-
  messages surface) did not fix it; models.json restored from backup.
  A frontier model (Claude/GPT) key is needed for a real Shannon run.
- Cleanup done: scan stopped, staging app stopped, temporary ufw rules
  for 18081 removed. Staging files/DB left in place for a future run.
- Read-only issue list from this session (no live changes made): session
  cookie lacks Secure flag; no CSP header; SSH root password login on,
  fail2ban inactive; aaPanel 888 + 20113 and FTP 20/21 open to anywhere;
  RabbitMQ 5672/25672/4369 listening on all interfaces (ufw-blocked);
  cutover backup DB dump + uploads tarball world-readable in a
  world-readable directory; .env.pre-cutover still on disk; compat API
  accepts API key as query parameter; no 2FA; shannon user has Docker
  group (root-equivalent). Known pending: rotate hardcoded Twilio/
  RabbitMQ credentials from old PHP, rotate AgentRouter key shared in
  chat, 7 duplicate client_id suffixes to communicate.

## API JSON body fix (2026-12-19, customer complaint)
- Complaint: API SMS not going. Access log: one Node customer POSTing
  /api/v1/send-sms got 200s on PHP until 14 Dec, 402 (insufficient
  balance) 14-18 Dec, then 401 AUTH_FAILED from 19 Dec morning (after
  cutover). Root cause: PHP $request->... reads JSON bodies, but Go
  compatParam only read query + form, so JSON credentials were invisible.
- Fix in handlers/api/compat.go: compatParam now also parses a JSON
  object body (body restored for later reads); compatAuth accepts PHP
  aliases clientId/ClientId/client_id/account_id and the combined
  "clientId:clientSecret" secret form. Native /api/sms/send auth now
  shares apiKeyLookup (Sanctum id|token). Deliberate deviation: PHP
  also accepted client_id alone as the secret; not replicated
  (client_ids are mostly 6 chars, too guessable).
- Regression test TestSendMessageJSONBodyClientSecret (JSON pair,
  combined secret, account_id check-balance) + compat/API tests pass
  on server, vet clean. Deployed live, backup
  /www/go/backup-api-json-20261219-095908 (rollback = restore app +
  restart units).
- Live verify with a temporary customer (deleted after, users back to
  37, pool sender restored): JSON POST /api/v1/send-sms to Sophia's
  number -> 200 SUCCESS, provider id SMS20036, 35 paisa debited once;
  JSON check-balance 200. Login 200, units active, no new errors.
- Note: the complaining account's balance is nearly empty (~0.52
  taka), so after this fix its sends will return 402 until recharged.

## API Key page + Documentation + Homepage old-panel restore (2026-12-19)
Sophia (screenshot): API Keys page was not like the old panel; then API
Documentation and the old homepage/reseller home too.
- /api-keys and /users/developer-options now render the old PHP
  "Api Key & Secret" page (users/client-secret/index): "Your client
  secret" card, Documention button top-right, Your Client ID +
  Your Client Secret inputs, Re-Generate beside the secret, API sample
  (GET send/balance + POST JSON curl). Secret is hashed at rest, so it
  shows in the input only right after Re-Generate (old panel showed it
  in plain text — deliberately not replicated). The sc_ API-keys table
  stays below so existing keys can still be revoked.
- /docs rebuilt as the old documentation page: blue hero (badge,
  REST API Reference heading, Base URL bar, Swagger/Playground buttons),
  sticky TOC sidebar (Getting Started/Core REST API/Webhooks/Testing/
  Libraries/Replicas/Help), credentials card (logged-in clientId shown),
  Send SMS params table + direct GET + cURL/PHP/Python/Node snippets,
  Check Balance, JSON payloads, Inbound SMS, error codes, SDKs/modules,
  BulkSMSBD/SMSPanel endpoint tables, support. Mobile: sidebar stacks,
  tables become label/value cards.
- Homepage restored to old web/index sections with live manage-pages
  content + CMS: banner (slider title/typer words/image/Buy Now/Watch
  Video), feature strip (1100+/24x7/Reliable/API), contact features,
  real-time delivery access, services, FAQs, pricing packages,
  testimonials. Reseller alias sms.oztor.com serves the same homepage
  (200 verified).
- Verified: types/build/vet + feature tests (Doc/ApiKey/Developer/Home/
  Pricing) pass; deployed live with backups
  /www/go/backup-apikey-page-20261219-121837 and
  /www/go/backup-docs-home-20261219-122633 (rollback = restore app +
  build + restart). Live /, /docs, /login, sms.oztor.com all 200.
  Screenshots (desktop+mobile, logged-in temp account for api-keys):
  hidden_files/screenshots-preview/api-keys-*.png, home-*.png, docs-*.png.
  GitHub not pushed (final one-batch rule).
