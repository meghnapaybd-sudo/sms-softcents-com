# DEPLOY / ROLLBACK / BACKUP

> First executed on the sms server 2026-12-18 evening (test deploy,
> localhost only). Full verified steps: INSTALL.md "Server deploy".

## Deploy (Go app, separate folder — live PHP untouched)
```bash
# on server, app dir /www/go/sms.softcents.com; build as www user
# (HOME=/www/go/sms.softcents.com, PATH includes node + go dirs)
npm install --no-audit --no-fund && npm run build
go build -o app .
./app migrate --force --seed --no-interaction   # test DB sms_go_test only, never live PHP DB
systemctl restart sms-go                        # systemd unit, 127.0.0.1:18080
curl -s http://127.0.0.1:18080/up
```
Never overwrite the server `.env` from a tarball (it holds the test DB
password + APP_KEY, chmod 600). Tarball excludes node_modules/.git/.env/
storage logs+cache/test DB/public/build; secret-scan + sha256 before upload.
Production env: APP_ENV=production, APP_DEBUG=false, SMS_GATEWAY stays `mock`
until a real provider is implemented and approved by Sophia.

## Rollback
- Go app is separate: `systemctl stop sms-go`; live PHP site is unaffected.
- Keep previous binary as `app.prev`; rollback = restore binary + restart + /up check.
- Domain switch (future) rollback: restore backed-up web-server config, reload, verify live URL.

## Backup / restore
- Before any switch: full backup of PHP source, DB dump, web-server/aaPanel config
  (store outside git; dumps contain customer data — never commit).
- Restore: put source/config back, import DB dump into a fresh DB, verify login + reports
  on a test hostname before touching the live domain. TBD exact aaPanel steps after inventory.

## Queue + scheduler (test deploy, mock only)
systemd units sms-go-queue (`app queue:work --queue=sms`, database driver)
and sms-go-schedule (`app schedule:work`: redispatch queued every minute,
low-balance report twice daily, plan expiry daily). Manage with
`systemctl status|restart sms-go-queue sms-go-schedule` or aaPanel.
PAYMENTS_MOCK=true only on the test deploy; live payment wiring stays off
until Sophia approval + gateway credentials.
