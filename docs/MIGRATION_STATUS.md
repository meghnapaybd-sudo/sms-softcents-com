# MIGRATION STATUS

Updated: 2026-12-19 (Asia/Dhaka). **Migration complete; Go app is LIVE.**

## Summary

| Item | Status |
|---|---|
| Live site | sms.softcents.com + sms.oztor.com on Go app since 2026-12-19 ~00:52 (Sophia approved). PHP app/DB kept intact for rollback, not deleted. |
| Data migration | A-to-Z, rehearsed on a copy, reconciled exact: 37 users, balances exact to the paisa, 4,956 SMS history, transactions 40, recharges 39, subscriptions 4, sender IDs 204 (5 live duplicates deduped), contacts 2,875 (1,143 duplicates deduped), plans/packages/prices, settings/content, 264 uploaded files (sha256 verified). Old passwords work. |
| Panel parity | Every old page rebuilt as its own Go page, exact old design/labels, admin/SP/SSP/customer, mobile responsive (tables become label/value cards on phones). Verified by logged-in screenshot audits: 638 + 977 page checks, 0 horizontal overflow. |
| SMS sending | Live. Web quick/group/bulk/campaign + native API + BulkSmsBd/SmsPanel compat APIs (GET, form and JSON bodies). Default sender = user's approved sender when none selected. Gateways: WhiteInfoBD default, per-sender gateway rows (Anbernet etc.) apply. |
| Payments | Online: SoftCents E-Pay (PipraPay) live, provider-verified exactly-once credit. Manual bKash (proof + admin approval). SSLCommerz off (sandbox/inactive in old system; enabling needs Sophia + live credentials). |
| Tests | 153 Go tests pass; go vet, TypeScript check, frontend build pass; role E2E admin/SP/SSP/customer pass. |
| Speed | Pages ~1–20ms server-local; live home/login/pricing 200. |
| GitHub | Private repo meghnapaybd-sudo/sms-softcents-com. Initial upload 2026-12-18 (713 files); final batch with live code + updated docs pushed 2026-12-19 (see HANDOFF for SHA). |
| Shannon (AI pentester) | Installed on sms server, AgentRouter/DeepSeek key configured server-side. Staging scan could not complete with DeepSeek Flash; frontier-model key needed. Never run against production. |

## Done after cutover (2026-12-19)

- Online payment checkout wired live (PipraPay) with webhook + return
  verification, idempotent credit, CSRF-exempt webhook routes.
- Report fix: legacy SMS history now appears in quick/group reports with
  old columns/filters. Login As buttons restored on admin user lists +
  overview. Imported customer role `user` → `customer` (28 accounts).
  Sender IP page 500 fixed.
- Mobile responsive rework: card tables, compact filters, 2-column KPI,
  drawer sidebar; verified 360/390/430px across all roles.
- Quick-SMS fixes: gateway `env:` config marker no longer disables
  gateways; default sender selection fixed (no literal "Non-Masking"
  sender); gateway rejections show as form errors, not 500.
- API JSON body fix: compat API reads JSON bodies like PHP did (customer
  complaint: Node JSON POSTs got 401); PHP auth aliases accepted.
- API Key & Secret page, API Documentation page and homepage/reseller
  home restored to the old panel's exact design/content.

## Remaining / known issues

1. Delete the temporary API test account created 2026-12-19 (see HANDOFF)
   once Sophia confirms her API test is done; users then back to 37.
2. Credential rotation (Sophia's action): hardcoded Twilio + RabbitMQ
   credentials found in old PHP code; AgentRouter key shared in chat;
   7 duplicate legacy `client_id`s got suffixes — those API clients must
   be told / regenerate.
3. Security hardening list (Sophia said "not now" on 2026-12-19): session
   cookie `Secure` flag, CSP header, SSH key-only login + fail2ban,
   aaPanel/FTP port IP whitelist, RabbitMQ localhost bind, cutover
   backup file permissions, remove `.env.pre-cutover`, compat API key in
   query string, admin 2FA, shannon Docker group. Details in HANDOFF.
4. First real customer online payment is the true end-to-end payment
   proof — monitor `online_payments` + journal.
5. PHP removal: only after a stable period + Sophia's approval.
6. Intentionally not replicated from old panel: System Settings `.env`
   editor form and `/clear-all` (dangerous); client secret shown only
   once after regenerate (old panel showed it in plain text).
7. Google Doc destination for project docs still undecided by Sophia.

## History (pre-cutover, condensed)

- 2026-12-18: public + read-only server inventory (Laravel 10.50.2 /
  PHP 8.2 / PostgreSQL 18 / RabbitMQ; 28 models, 104 controllers,
  267 views, 41 tables, ~358 routes). Go 1.27.5 + Node 26.15.1 installed
  on the sms server; Go app built module-by-module in
  `/www/go/sms.softcents.com` with test DB, mock gateway, preview on
  :8443 (closed after cutover). Parity phases, role E2E, speed checks,
  data rehearsal (41/41 tables, 10,086 rows, balances exact) all passed
  before Sophia approved the switch. Full detail: HANDOFF.md history and
  CHANGELOG.md.
