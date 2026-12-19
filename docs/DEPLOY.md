# DEPLOY / ROLLBACK / BACKUP

Updated: 2026-12-19. The Go app is LIVE on sms.softcents.com +
sms.oztor.com. Treat every deploy as a live change: backup first,
rollback ready, verify after, no user disruption.

## Live layout

- App dir `/www/go/sms.softcents.com` (www:www), binary `./app`
  (NOTE: the service binary is `./app`, not `sms-go-app`), listens on
  `127.0.0.1:18080`; nginx proxies both domains to it.
- systemd units: `sms-go`, `sms-go-queue`, `sms-go-schedule`
  (`systemctl status|restart sms-go sms-go-queue sms-go-schedule`,
  logs `journalctl -u sms-go`).
- Production DB `sms_go_prod` (PostgreSQL 18). Server `.env` (chmod 600)
  holds DB + gateway/payment credentials — **never overwrite it** from a
  tarball, never commit it, never print its values.
- Old PHP app `/www/wwwroot/sms.softcents.com` + its DB: rollback only.

## Deploy a fix (verified pattern, used repeatedly 2026-12-19)

```bash
# 1. Backup current live binary + build output on the server, e.g.
#    /www/go/backup-<name>-<yyyymmdd-hhmmss>  (app + public/build + changed source)
# 2. Upload secret-scanned source tarball (exclude node_modules, .git,
#    .env*, storage, public/build, public/uploads, binary), verify sha256.
# 3. On server, as www user (HOME=/www/go/sms.softcents.com,
#    PATH includes /www/server/nodejs/v26.15.1/bin and /usr/local/go/bin):
npm install --no-audit --no-fund && npm run build
go vet ./... && go test ./...
go build -o app .
./app migrate --force --no-interaction   # only if migrations changed
systemctl restart sms-go sms-go-queue sms-go-schedule
curl -s http://127.0.0.1:18080/up
# 4. Verify from outside: https://sms.softcents.com/ /login /pricing 200,
#    sms.oztor.com 200, queue jobs 0, no new ERROR in journal.
```

## Rollback

- App fix rollback: restore the backup `app` binary (+ `public/build`)
  and `systemctl restart sms-go sms-go-queue sms-go-schedule`, then
  verify `/up` and live URLs.
- Full cutover rollback (back to PHP): restore the original nginx vhosts
  from `/www/go/cutover-backup-20261219-005011` and reload nginx — a few
  seconds. That backup also holds the pre-cutover DB dump, uploads
  tarball, env copies (600) and SHA256SUMS. Note: data written to the Go
  DB after cutover would not be in the PHP DB; reconcile before any such
  rollback.
- Per-fix backups exist under `/www/go/backup-*` and
  `/www/go/payments-backup-*` (see HANDOFF history for names/dates).

## Backup rules

- Before any live change: DB dump + uploads + vhost/config backup,
  stored outside git (dumps contain customer data — never commit).
- Restore rehearsal: import into a fresh DB, verify login + reports +
  balances on a test hostname/port before touching the live domain.
- Known issue: cutover backup dump/tarball are world-readable — tighten
  permissions when Sophia approves the hardening list (HANDOFF).

## Queue + scheduler

`sms-go-queue` runs the database queue (SendSmsJob dispatch);
`sms-go-schedule` runs redispatch/low-balance/plan-expiry/gateway
polling/inbox sync. After deploys confirm both are active and the queue
drains to 0. Never send a real test SMS/payment without Sophia's
explicit authorization for that send (her own number only).
