# AGENTS.md — rules for any AI agent working on this repo

Owner: Sophia / SOFTCENTS SYSTEMS. She directs in short messages (Bangla
script / Roman Bangla); reply in **Bangla script**, short and simple, one
question at a time. Batch anything needing approval into as few prompts as
possible — repeated permission prompts frustrate her. Finish and test work
yourself before reporting; verify by actually logging in and looking at
pages (screenshots), never claim parity from code/tests alone. Update the
docs as part of every task; GitHub updates go in **one final batch** at the
end of a task, not intermediate pushes.

## Hard rules (never break)

1. **Live system, no user disruption.** sms.softcents.com (+ sms.oztor.com)
   is LIVE on the Go app since 2026-12-19. Before any live change: backup
   first, keep a tested rollback, deploy carefully, verify live 200s +
   error log + queue after. The old PHP app/DB stay intact for rollback;
   never delete PHP, switch domains, or change DNS without Sophia's
   explicit approval of that exact step.
2. **Exact old-panel replica.** Dashboard and every page/option must match
   the old PHP panel exactly (design, icons, menus, labels in English,
   table columns, edit/create/approval pages, invoice/payment/gateway,
   API key/documentation, homepage), for admin / reseller (SP) /
   sub-reseller (SSP) / customer, each role seeing only its own features,
   mobile responsive throughout. Reference: `php/` source + page
   checklists in `docs/`. No redesign, no renamed labels.
3. **A-to-Z data.** Nothing may be left behind: users, balances (exact to
   the paisa), transactions, history, activity, dates, sender IDs, APIs,
   products/packages/prices, terms/content, uploaded files. Rehearse on a
   copy and reconcile counts/balances before any live data change.
4. **No real SMS / call / payment / balance deduction in tests** except a
   single test Sophia explicitly authorizes to her own number. Each later
   test send needs its own authorization. Dev/staging use the mock gateway
   (`SMS_GATEWAY=mock`) and mock payments.
5. **No secrets anywhere.** No `.env`, passwords, API keys, gateway/payment
   credentials, DB dumps, or customer data in git, docs, logs, chat, or
   reports. Credentials live only in the server `.env` (chmod 600).
   Secret-scan before every push; if a hardcoded secret is found, stop and
   report — do not push. Sophia will not supply credentials separately;
   take existing ones from the live server, server-side only.
6. **Repo stays private**: `meghnapaybd-sudo/sms-softcents-com`. Never make
   it public. Never push to `softcents/sms-softcents` (public, ownership
   unconfirmed).
7. **Super fast.** The Go app must stay fast (pages ~1–20ms server-local).
   Indexes, pagination, optimized frontend build. A slow module is not
   done; say so plainly with measurements.
8. **Pentest tools (Shannon) never against production.** Shannon is
   installed on the sms server for staging/test targets only. A real scan
   needs a frontier-model (Claude/GPT) key; the current DeepSeek key could
   not complete a scan (see HANDOFF).

## Workflow

- Read `docs/HANDOFF.md` first (current state at top); update it last.
- Every code change updates the matching docs in the same final batch
  (README / INSTALL / ARCHITECTURE / MIGRATION_STATUS / HANDOFF / DEPLOY /
  CHANGELOG as relevant) so any agent can open the repo and continue.
- Only write commands you actually ran and verified; mark the rest TBD.
- Laravel Go is beta: verify APIs against the installed framework version
  (`go/go.mod`), never guess from Laravel PHP.
- Server layout: Go app `/www/go/sms.softcents.com` (binary `./app`,
  127.0.0.1:18080), systemd units `sms-go`, `sms-go-queue`,
  `sms-go-schedule`; production DB `sms_go_prod` (PostgreSQL 18); old PHP
  at `/www/wwwroot/sms.softcents.com`. Deploy/rollback: `docs/DEPLOY.md`.
- After a GitHub push, record branch + commit SHA in `docs/HANDOFF.md`
  (next batch) and report SHA + file count + repo link to Sophia.
