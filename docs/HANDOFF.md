# HANDOFF — current state for the next agent

Updated: 2026-12-18 night (Asia/Dhaka). Last commit: none yet (repo access pending).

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
- GitHub meghnapaybd-sudo/sms-softcents-com still returns 404 via connector
  (rechecked 2026-12-18 evening; only vsms-softcents-com is visible under
  that account) — repo may not be created, or not selected in the Muse
  GitHub App installation. Nothing pushed; never push to public
  softcents/sms-softcents. Docs staging synced in hidden_files/github-upload/.

## Next tasks (priority)
1. Sophia: verify private repo sms-softcents-com exists under meghnapaybd-sudo
   and is selected in GitHub App installation; then push docs + sanitized PHP
   source first, Go code after (snapshot-push procedure).
2. Rotate Twilio + RabbitMQ credentials found hardcoded in PHP source.
3. Close parity gaps module by module (MIGRATION_STATUS order); tests +
   per-module speed vs PHP; redeploy to /www/go/sms.softcents.com +
   `systemctl restart sms-go` + /up verify after each module; screenshots
   for Sophia. Next small candidates: sender IP whitelist, templates
   delete-all/status-toggle, inbox.
4. Queue worker + scheduler parity (not running yet; mock only).
5. Only after parity+tests+speed: propose backed-up domain switch; PHP last.

## Blockers / known issues
- GitHub repo access 404 (above).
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
- GitHub repo still 404 at last connector check; push staging when access
  appears (sanitized PHP + docs first, then Go).
- Next: WHMCS provisioning, online payment checkout (needs Sophia approval
  + gateway credentials), impersonation/white-label/profit credit, CMS
  pages, Excel import/export, enable queue worker systemd unit, screenshots
  when a browser is available, credential rotation (Twilio/RabbitMQ).
