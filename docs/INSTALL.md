# INSTALL — from zero

> Commands below were verified locally and on the sms server on 2026-12-18
> unless marked TBD. Never put real secret values in this file;
> `.env.example` lists key names only.

## Requirements
- Server (verified 2026-12-18 evening): Debian 13, aaPanel, nginx 1.28.3,
  PHP 8.2.36, PostgreSQL 18.7, Redis, RabbitMQ. Live PHP app at
  /www/wwwroot/sms.softcents.com (Laravel 10.50.2) — untouched by this work.
- Installed on the sms server (verified 2026-12-18 evening):
  - Go 1.27.5 at `/usr/local/go/bin/go`
  - Node.js v26.15.1 + npm 11.21.3 at `/www/server/nodejs/v26.15.1/bin/`
    (aaPanel Node manager path)
  - Laravel CLI 0.5.5 at `/root/.laravel/bin/laravel`
  - Go app folder `/www/go/sms.softcents.com` (www:www, outside web root)
- PostgreSQL 18 (production, matches live) / SQLite (local dev + tests).
  Drivers compiled in: `postgres` + `sqlite` (bootstrap/app.go);
  MariaDB/MySQL driver was removed 2026-12-18 — live DB is PostgreSQL and
  nothing in this app uses MariaDB. Migrations are schema-builder only
  (no raw SQL); verified on local PostgreSQL 17.5 and on the server's
  PostgreSQL 18 test database `sms_go_test` (14 migrations + seed,
  2026-12-18 evening).
- Laravel CLI optional: `curl -fsSL https://laravel.com/install.sh | sh`, then
  `laravel new example-app --go`. Or clone this repo's `go/` folder directly.

## Go app — local
```bash
cd go
cp .env.example .env        # fill values locally, never commit .env
# DATABASE_URL: postgres://user:pass@127.0.0.1:5432/sms_softcents?sslmode=disable
#           or  sqlite:database/database.sqlite  (local only, .env.example default)
npm install
npm run build               # optimized frontend build
go run . migrate            # create tables (test/dev DB only, never live DB)
go run .                    # serves; health check: curl http://127.0.0.1:8000/up
go test ./...               # tests use mock gateway; no real SMS
go vet ./...
go build -o app .           # production binary; put public/ + storage/ beside it
```

## Server deploy (verified 2026-12-18 evening, live site untouched)
The Go app runs as a test deploy on localhost only; no public port, domain,
or nginx config was changed. Steps actually run:

```bash
# 1. Upload a secret-scanned tarball of the app source (node_modules, .git,
#    .env, storage logs/cache, test DB, prebuilt public/build excluded),
#    verify sha256 on both ends, extract:
tar -xzf sms-go-app.tgz -C /www/go/sms.softcents.com
mkdir -p /www/go/sms.softcents.com/storage/framework/{cache,sessions} \
         /www/go/sms.softcents.com/storage/{logs,app/public,app/private}
chown -R www:www /www/go/sms.softcents.com

# 2. Isolated test database (live DB sms_softcents untouched): role + DB
#    sms_go_test, password generated on the server (openssl rand) and written
#    only into the app .env (chmod 600, www:www). .env values:
#    APP_ENV=production, APP_DEBUG=false, APP_URL=http://127.0.0.1:18080,
#    DATABASE_URL=postgres://sms_go_test:<server-only>@127.0.0.1:5432/sms_go_test?sslmode=disable,
#    SMS_GATEWAY=mock, SESSION/CACHE/QUEUE drivers = database.

# 3. Build as the www user (HOME set to the app dir so npm/go caches land there):
cd /www/go/sms.softcents.com
runuser -u www -- env HOME=/www/go/sms.softcents.com \
  PATH=/www/server/nodejs/v26.15.1/bin:/usr/local/go/bin:/usr/bin:/bin \
  npm install --no-audit --no-fund
runuser -u www -- env HOME=/www/go/sms.softcents.com \
  PATH=/www/server/nodejs/v26.15.1/bin:/usr/local/go/bin:/usr/bin:/bin \
  npm run build
runuser -u www -- env HOME=/www/go/sms.softcents.com \
  PATH=/usr/local/go/bin:/www/server/nodejs/v26.15.1/bin:/usr/bin:/bin \
  go build -o app .

# 4. App key + migrate/seed the TEST database only:
runuser -u www -- env HOME=/www/go/sms.softcents.com ./app key:generate --no-interaction
runuser -u www -- env HOME=/www/go/sms.softcents.com ./app migrate --force --seed --no-interaction

# 5. Run under systemd (unit /etc/systemd/system/sms-go.service):
#    User=www, WorkingDirectory=/www/go/sms.softcents.com,
#    ExecStart=/www/go/sms.softcents.com/app serve --host 127.0.0.1 --port 18080,
#    Restart=on-failure, enabled at boot. aaPanel note: the app folder is
#    aaPanel-visible; manage the process with systemctl for now
#    (systemctl status|restart sms-go, journalctl -u sms-go).
systemctl daemon-reload && systemctl enable --now sms-go

# 6. Verify (all 200 on 2026-12-18; warm timings in MIGRATION_STATUS.md):
curl -s http://127.0.0.1:18080/up
curl -s -o /dev/null -w '%{http_code} %{time_total}s\n' http://127.0.0.1:18080/
```

Redeploy: upload new tarball, rebuild (steps 3–4 as needed; keep the server
`.env`, never overwrite it from a tarball), `systemctl restart sms-go`,
re-verify `/up`. Keep the previous binary as `app.prev` for rollback.

## .env keys (names only — see go/.env.example)
APP_NAME, APP_ENV, APP_KEY, APP_DEBUG, APP_URL, DATABASE_URL, REDIS_URL,
SESSION_DRIVER, CACHE_STORE, QUEUE_CONNECTION, SMS_GATEWAY (only `mock` implemented;
any other value fails closed), SMS_MASKING_RATE_PAISA, SMS_NONMASKING_RATE_PAISA,
SMS_DLR_SECRET, MAIL_* , FILESYSTEM_DISK. Production: APP_ENV=production, APP_DEBUG=false.

## Queue / cron
- Queue worker: TBD exact command for installed version (check `./app list`);
  not running yet on the server (mock gateway, test deploy). Run under a
  second systemd unit / aaPanel process manager when needed.
- Scheduler/cron: TBD after live PHP cron inventory from server.

## Web server / aaPanel / SSL (deploy-time, not yet done)
- Go app currently listens on 127.0.0.1:18080 only (systemd `sms-go`).
  Reverse-proxy only when Sophia approves the backed-up switch step.
  Do not change live nginx config before that.
- SSL: existing live certificate stays with the PHP site until switch; then aaPanel
  Let's Encrypt for sms.softcents.com. TBD.

## Verify
```bash
/usr/local/go/bin/go version && /www/server/nodejs/v26.15.1/bin/node --version
systemctl is-active sms-go
curl -s http://127.0.0.1:18080/up
go test ./...   # local; 22 tests pass
```

## Production (live since 2026-12-19)

The steps above built the test deploy; production is the same app dir
`/www/go/sms.softcents.com` now serving sms.softcents.com +
sms.oztor.com via nginx proxy to 127.0.0.1:18080, DB `sms_go_prod`,
live SMS gateway + PipraPay credentials wired server-side in `.env`
(600) only. Cutover record, backups and rollback: DEPLOY.md + HANDOFF.md.
For a fresh install elsewhere: clone `go/`, copy `.env.example` to `.env`
(fill values locally, never commit), create a PostgreSQL DB, run
`npm install && npm run build`, `go build -o app .`,
`./app migrate --force --seed --no-interaction`, run `./app` behind nginx
with the queue/scheduler units from DEPLOY.md. Keep `SMS_GATEWAY=mock`
and mock payments until real provider credentials are approved.
