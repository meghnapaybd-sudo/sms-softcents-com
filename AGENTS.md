# AGENTS.md — rules for any AI agent working on this repo

## Hard rules (never break)
1. **Live site untouched**: do not modify the live PHP site, live database, domain/DNS,
   or web-server config (nginx / aaPanel Multi-WebServer switch) unless Sophia explicitly
   approves that exact step with a backup plan. PHP removal / domain switch is a separate
   later step, only after parity + tests + speed pass.
2. **No real SMS, no balance deduction in tests**: tests/dev use the mock gateway only
   (`SMS_GATEWAY=mock`). Never call a real SMS gateway, never charge a real customer.
3. **No secrets anywhere**: no `.env`, passwords, API keys, gateway credentials, DB dumps,
   or customer data in git, docs, logs, or reports. Secret-scan before every push;
   if a hardcoded secret is found, stop and report — do not push.
4. **Repo stays private.** Never make it public. Never push to `softcents/sms-softcents`
   (public, ownership unconfirmed).
5. **Super fast**: each migrated module is speed-compared against the PHP version
   (indexes, Redis cache, pagination, optimized frontend build). A slow module is
   not live-ready; say so plainly.
6. Work in a separate folder on the server (e.g. `/www/go/sms.softcents.com`, outside
   web root), manageable via aaPanel. Do not disturb the cp.softcents.com migration.

## Workflow
- Read `docs/HANDOFF.md` first; update it last.
- Every commit that changes code must update the matching docs in the **same commit**
  (README/INSTALL/ARCHITECTURE/MIGRATION_STATUS/HANDOFF/DEPLOY/CHANGELOG as relevant).
- Only write commands you actually ran and verified; mark anything unverified as TBD.
- Laravel Go is beta: verify APIs against the installed framework version's docs
  (`go.mod`), never guess from Laravel PHP.
- Commit messages: short, state module + what changed. Push after each meaningful unit.
- After pushing, record branch + commit SHA in `docs/HANDOFF.md` (next commit) and report.
