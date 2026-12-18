# HANDOFF — current state for the next agent

Updated: 2026-12-18 night (Asia/Dhaka). Repo: https://github.com/meghnapaybd-sudo/sms-softcents-com (private, branch main).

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
