# Softcents SMS — sms.softcents.com

Bulk SMS platform (masking / non-masking SMS, sender ID, HTTP API, delivery
reports/DLR, contacts & groups, packages/balance, bKash payment) being migrated
from Laravel PHP to **Laravel Go** (https://github.com/laravel/go, beta/pre-1.0).

- Live site: https://sms.softcents.com (Laravel PHP, nginx — do not touch, see AGENTS.md)
- This repo (private): total project source + Go migration, kept updated every commit
  so any AI agent can open it and continue the work.
- Owner: Sophia / SOFTCENTS SYSTEMS. Support: support@softcents.com, 09617510222.

## Start here (any agent)
1. Read `AGENTS.md` — hard rules first.
2. Read `docs/HANDOFF.md` — current state, blockers, next tasks in priority order.
3. Read `docs/MIGRATION_STATUS.md` — what is done / remaining, test & speed results.
4. `docs/INSTALL.md` to run it, `docs/ARCHITECTURE.md` for module/DB/API map,
   `docs/DEPLOY.md` for deploy/rollback/backup.

## Stack
- Current live (verified 2026-12-18): Laravel 10.50.2 / PHP 8.2, nginx, PostgreSQL 18, RabbitMQ.
- Target: Laravel Go v0.4.0 (go.laravel.com), Go 1.27+, Node LTS, Inertia+React+TS+Tailwind,
  PostgreSQL 18, Redis, compiled single binary, managed via aaPanel Go Project.
- Hard requirement: super fast — every module speed-compared vs PHP before go-live.

## Repo map (planned)
- `php/` — current Laravel PHP source snapshot (secrets/.env/customer data excluded)
- `go/` — Laravel Go app (module `app`)
- `docs/` — install, architecture, migration status, handoff, deploy
- `README.md`, `AGENTS.md`, `CHANGELOG.md`
