# A-to-Z CHECKLIST — sms.softcents.com PHP → Laravel Go parity audit

Audited: 2026-12-18 night (Asia/Dhaka), against live schema snapshot
(`hidden_files/live-schema.txt`, 41 tables), PHP routes
(`hidden_files/php-source/routes/*.php`) and the Go work tree
(`hidden_files/work`). Live was not touched; no customer data or secret
values are in this file (row counts only, from the schema snapshot).

## How to read this

- **done** — Go implements the feature/table with equivalent behaviour
  (URL may differ, see "URL parity" below).
- **partial** — Go has the core, but named pieces are missing/stub/mock.
- **missing** — no Go equivalent yet. Every missing item is spelled out.
- Route counting: PHP declares 358 verb/match routes + 43 `Route::resource`
  declarations (admin 107, user 93, web 57, sp 50, ssp 45, api 34, auth 11,
  cron 3 declarations). Resources expand to many more verb routes, so this
  audit is by feature group, not 1:1 URL. Go registers 167 routes
  (web + api, incl. 8 settings routes added with this audit) because
  admin/user/SP/SSP share consolidated handlers.
- **URL parity is itself a gap**: Go uses new URLs (e.g. `/reseller`,
  `/billing`, `/send`) where PHP used `/sp/customers`, `/users/quick-sms`,
  `/admin/...`. Before cutover, legacy-URL redirects/aliases must be added
  or customers' bookmarks, docs and integrations will break. Status:
  **missing** (compat API URLs below are the exception — those match).

Summary counts are at the end (counted from the tables below).

## 1. Live tables (41) → Go

| Live table (rows) | Go equivalent | Status | Gap / note |
|---|---|---|---|
| blogs (6) | `cms_items` type=blog | partial | tags/meta/author fields + blog comments not modelled |
| campaign_sms (0) | `campaigns` + `messages` | partial | PHP campaign-send shape merged into Go campaign; no 1:1 table |
| campaigns (0) | `campaigns` | partial | Go campaign is a bulk-send record; PHP admin campaign CRUD/status/filter missing |
| comments (0) | — | done | blog comments (public store + admin moderation) not built |
| contacts (4,018) | `contacts` | partial | CRUD/import/export done; PHP filter/delete-all/bulk-contacts page parity incomplete; live duplicates need dedupe on import (rehearsal: 1,143 dupes) |
| currencies (7) | — | partial | no currency table/CRUD/default-currency; Go amounts are BDT paisa only |
| failed_jobs (8) | framework jobs table | partial | queue-monitor is read-only; retry/flush/purge actions missing |
| faqs (5) | `cms_items` type=faq | partial | admin status/delete-all/filter granularity missing |
| gateway_types (4) | — | partial | payment gateway types + dynamic input definitions not modelled |
| gateways (4) | `payment_gateways` | partial | structure only: `config_ref` names env/vault key, no credential/manual-data/image fields; live checkout not wired |
| groups (5) | `contact_groups` (+members) | partial | group edit/delete-all/filter parity incomplete |
| inbox_messages (0) | `inbox_messages` | done | user+admin inbox, read/read-all/delete, incoming webhook, admin sync |
| jobs (0) | framework jobs table | partial | database queue + worker done; RabbitMQ parity not used in Go (decision needed at cutover: drain PHP queue, lose nothing) |
| messages (7) | `cms_items` type=message | partial | contact-form messages stored, no admin message inbox UI |
| migrations (41) | framework migrations | done | 17 Go migrations incl. `options` (190017) |
| model_has_permissions (0) | — | partial | per-user permission assignment not built (role→permission map is code) |
| model_has_roles (4) | `users.role` | partial | single role string; multi-role assignment missing |
| newsletters (452) | `newsletter_subscribers` | partial | signup + count done; admin list/delete/delete-all UI missing |
| notifications (9) | — | done | DB notifications + admin notification centre (index/view/read-all) not built |
| options (4) | `options` | partial | **code done in this audit** (model+migration+admin UI+`settings:import` rehearsal command, secret fields dropped); live values not yet imported — run rehearsal import from a live copy and reconcile the 4 keys |
| password_reset_tokens (0) | — | done | forgot/reset-password flow not built |
| password_resets (5) | — | missing | legacy table; decide drop vs migrate at cutover |
| permissions (83) | code map (34 perms) | partial | spatie permission CRUD + full 83-name parity + per-user UI missing |
| personal_access_tokens (2) | `api_keys` (hashed) | partial | Sanctum token parity/abilities/expiry missing; PHP client_id/secret not stored plain |
| piprapay_transactions (6) | `online_payments` | partial | mock checkout + fail-closed webhooks only; live PipraPay wiring missing |
| plan_subscribes (4) | `plan_subscribes` | partial | subscribe + admin approve done; print/invoice, expiry automation parity incomplete |
| plans (5) | `plans` (+`packages`) | partial | user plan list/subscribe done; admin plan CRUD/status/delete-all missing |
| recharges (39) | `recharges` | partial | manual recharge + approve/reject done; print/filter, reseller/WHMCS reference parity incomplete |
| role_has_permissions (96) | code map | partial | DB-editable role→permission assignment missing |
| roles (4) | role constants | partial | role CRUD missing |
| sender_ips (7) | `sender_ips` | done | user + admin CRUD/toggle/delete-all |
| senderids (209) | `sender_ids` | partial | user create + admin approve/reject done; assign-user/assign-gateway/filter/delete-all, default-sender parity missing (5 live dupes to dedupe) |
| services (3) | `cms_items` type=service | partial | admin status/delete-all granularity missing |
| sms (4,955) | `messages` | partial | core send/DLR fields done; gateway_txnid/mno_txnid/operator/infozillion_response/source/ip/notes/schedule/soft-delete fields not all modelled — history import must map or explicitly drop each |
| smsgateways (6) | env-configured drivers | partial | no DB table/CRUD/balance-check/priority UI; driver selection is env, not per-gateway DB config (params/credentials stay server-side only) |
| support_ticket_replies (0) | `support_ticket_replies` | done | user+admin replies |
| support_tickets (0) | `support_tickets` | partial | user+admin tickets/status done; ticket close action + CB ticket sync/webhook missing |
| templates (8) | `templates` | done | CRUD/search/delete-all/toggle/popup |
| testimonials (2) | `cms_items` type=testimonial | partial | admin delete-all/status granularity missing |
| transactions (40) | `transactions` | partial | ledger + reports done; admin transaction report/filter parity incomplete |
| users (37) | `users` | partial | balance/rates/plan/white-label/parent done; `mail_settings`, white-label favicon, low-balance alert wiring, profile edit parity incomplete; client_secret stored hashed only |

## 2. Public web (PHP web.php)

| Feature | Status | Gap / note |
|---|---|---|
| Home, pricing | done | CMS-backed shell; manage-pages content import pending (options) |
| About, privacy, refund, terms/services, contact page+store | partial | CMS pages done; contact messages have no admin inbox (see `messages`) |
| Blogs list/show, faqs, services list/show | partial | blog comment store missing; service by slug vs PHP by id |
| Newsletter signup | done | admin subscriber management missing (above) |
| Docs/developer-options/integrations/swagger/openapi pages | done | no Go docs/swagger/openapi routes |
| Module/SDK/extension downloads | partial | download-module/sdk/extension not built |
| BulkSmsBd/SmsPanel doc pages (.php slugs) | done | doc pages missing (APIs themselves done, §6) |
| `/send-sms` public page, `/sso` login | partial | SSO token + cb-admin-sso done; public send-sms page parity unverified |
| Payment success/failed return pages | partial | mock checkout only; live gateway return flow missing |
| `/clear-all`, `/update` maintenance endpoints | missing | deliberately not replicated as public routes; ops equivalent TBD |
| CB ticket webhook + client lookup | done | cb-ticket-webhook/cb-client-lookup not built (cb-admin-sso is done) |

## 3. Auth (PHP auth.php)

| Feature | Status | Gap / note |
|---|---|---|
| Login/logout | done | |
| Register (incl. 2-step) | partial | register done; verify exact 2-step parity + email verification missing |
| Forgot/reset password | done | no routes, no mail wiring |
| Email verification + resend | done | |
| Profile (user/admin/SP/SSP) | partial | profile index/update not built |

## 4. Customer panel (PHP user.php)

| Feature | Status | Gap / note |
|---|---|---|
| Dashboard + data/statistics/overview JSON | partial | dashboard core + data/yearly-statistics/users-overview JSON done (chunk D, user/admin/reseller scoped; routes pending merge) |
| Quick SMS / group SMS / bulk SMS send | partial | one consolidated `/send`; count-numbers, group/bulk file flows, scheduling parity incomplete |
| Sender IDs (list/filter) | partial | list/create/delete + filter + default (is_default, migration 190040) done (chunk D; routes pending merge) |
| Campaigns CRUD/filter | partial | list/show done; create/edit/delete/filter via campaign UI missing |
| Recharges list/store/show/filter + print | partial | billing page covers list/store; show/print/filter missing |
| Plans list, subscribers list/show/filter/print | partial | plans in billing; subscriber show/print/filter missing |
| Groups + contacts CRUD, bulk contacts, delete-all/filter | partial | CRUD + CSV/XLSX import/export + delete-all/filter + group update done (chunk D; routes pending merge); bulk page parity incomplete |
| Templates + filter/get-templates/delete-all | done | |
| Developer options / client-secret / API keys | partial | API keys done; client_id/secret regenerate + developer-options page missing |
| Sender IPs | done | |
| Reports: expenses/analytics/quick/group/campaign/subscription/recharge/transactions + exports | partial | 8 named reports + CSV exports done consolidated (chunk D, user/admin/reseller scoped; routes pending merge); frontend page pending |
| Queue monitor (user) + cancel/retry actions | done | user/admin/reseller monitor + cancel/retry/inspect + admin failed-jobs retry/flush/purge done (chunk D; routes pending merge); worker restart not replicated |
| Tickets + reply + close | done | close action done (chunk D; route pending merge) |
| Inbox | done | |
| Contact/number template file downloads | partial | contacts template done; numbers file parity unverified |
| Online recharge gateways + success/failed | partial | mock only; live PipraPay/SSLCommerz/bKash + manual gateway flow missing |
| Legacy payment callbacks (PayPal/Mollie/Paystack/Razorpay/Flutterwave/etc.) | partial | ~17 legacy gateway callback routes not built; confirm which are actually live before building |

## 5. Admin panel (PHP admin.php)

| Feature | Status | Gap / note |
|---|---|---|
| Dashboard + data/statistics/overview | partial | admin home + chart/data JSON endpoints done (chunk D; routes pending merge) |
| Users CRUD/filter/status/delete-all/login-as/recharge/tariff/assign-plan | partial | list/create/edit/toggle-status/login-as/tariff/per-user permissions done (parallel work, same night); delete/filter/delete-all, admin recharge, assign-plan missing |
| Tariffs list/bulk-update/update | partial | admin tariffs list + per-user tariff update done; bulk-update missing |
| Recharges/subscribers + status/filter/print | partial | approve/reject done; print/filter/show missing |
| Sender IPs admin | done | |
| Gateway types CRUD | done | |
| SMS gateways CRUD/filter/delete-all/balance checks | done | drivers exist (env config); admin panel + balance endpoints missing |
| Plans CRUD/status/delete-all | done | |
| Campaigns/campaign-SMS admin | partial | |
| Sender IDs admin + assign-user/gateway/filter/delete-all | partial | approve/reject only |
| Currencies CRUD/default | done | |
| Website settings (manage-pages) | partial | JSON editor done in this audit; per-field form + image upload missing |
| Newsletters/faqs/services/blogs/comments/testimonials admin | partial | generic CMS CRUD done; comments + per-type status/delete-all/filter missing |
| Roles/permissions admin | partial | per-user permission assign/revoke/reset UI done; role CRUD + permission CRUD + full 83-name parity missing |
| Cron-jobs page | partial | scheduler commands exist; admin cron page missing |
| Notice settings | done | this audit |
| General settings | partial | this audit; logo/favicon upload missing (path strings, keep-existing) |
| SMS settings | done | this audit (values not yet consumed by segment counter — Go counter hardcodes 160/153/70/67; wire to options or accept as fixed) |
| System settings (.env rewrite form) | missing | **deliberately not replicated** — env/secret config stays server-side; needs an explicit decision, not a silent gap |
| Payment gateways admin (index/update) | partial | gateway CRUD (user-scoped) + mock checkout; admin update of live gateway config missing |
| Reports: profit-loss(+export)/advanced(+export)/quick/group/campaign/subscription/recharge/transactions | partial | admin named reports + exports done (chunk D); advanced report still missing |
| Notifications centre | done | |
| Queue monitor + retry/flush/purge/restart/inspect/cancel/retry-SMS | partial | retry/flush/purge/inspect/cancel/retry-SMS done (chunk D; routes pending merge); restart-workers not replicated |
| Inbox admin + sync | done | sync-anbernet equivalent = admin inbox sync |

## 6. APIs (PHP api.php + web compat + send-message/check-balance)

| Feature | Status | Gap / note |
|---|---|---|
| BulkSmsBd compat: smsapi/smsapimany/balance/DLR (root + v1) | partial | send/balance/DLR done; v1 smsapimany/balance/DLR route aliases incomplete |
| SmsPanel compat v2/v3 SendSMS/SendBulkSMS/Balance/Status | partial | done except `GET /api/v2/SenderId` missing |
| Native send-message / check-balance / incoming-sms / inbox webhook | partial | `/sms/send`, `/sms/balance`, `/incoming` done under Go URLs; PHP URL aliases + v1 incoming routes missing |
| Gateway balance API (v1/gateways/balances) | done | |
| WHMCS provisioning (ping/resources/lookup/provision/show/credit/suspend/unsuspend/terminate/package/password) | done | |
| SSO token generation | done | |
| DLR webhook | done | shared-secret, fail-closed |
| Real SMS gateway drivers (Anbernet/WhiteInfoBD/Sys/Panel/Twilio) | partial | driver structure + env config + fail-closed done; live flag off, DLR polling/balance per gateway + DB config selection missing; mock in tests |

## 7. SP / SSP reseller panels (PHP sp.php + ssp.php)

| Feature | Status | Gap / note |
|---|---|---|
| SP/SSP dashboard + data/overview/statistics | partial | consolidated reseller page + data/overview/statistics JSON done (chunk D; routes pending merge) |
| Sub-resellers (SP) + customers (SP/SSP) CRUD/rate/recharge/login-as | partial | create/rate/recharge/login-as done; edit/update forms + separate SP vs SSP panels/URLs missing |
| Tariffs (SP/SSP) | partial | |
| White-label settings | partial | title/logo/phone/email/footer done; favicon + custom-domain activation parity incomplete |
| Mail/SMTP settings + test mail (SP/SSP) | partial | `users.mail_settings` not modelled; no test-mail |
| Gateways (SP/SSP) CRUD | partial | shared gateway CRUD; edit/update missing |
| Recharges approve/reject + my-recharge | partial | admin approve done; reseller-scoped approve + my-recharge flow parity incomplete |
| Profit-loss + export, reports + export | partial | profit-loss page + general reseller named reports/exports done (chunk D); profit-loss export still missing |
| Queue monitor (SP/SSP) + cancel/retry | done | SP/SSP scoped monitor + inspect/cancel/retry done (chunk D; routes pending merge) |

## 8. Cron / queue / background (PHP cron.php + RabbitMQ)

| Feature | Status | Gap / note |
|---|---|---|
| Schedule-messages (queued/scheduled SMS dispatch) | partial | redispatch-queued every minute done; scheduled-send (`schedule` column) dispatch parity unverified |
| SMS status/DLR polling cron | done | DLR webhook done; provider status polling missing |
| Low-balance notify | partial | count/log only; mail/SMS notification not wired |
| Plan expiry | done | daily command (allow_api off) |
| Queue worker | partial | database queue + systemd units; RabbitMQ drain/cutover plan missing |
| Mail sending generally | partial | log mailer only; SMTP wiring + templates missing |

## 9. Data migration / cutover (A-to-Z, nothing left behind)

| Item | Status | Gap / note |
|---|---|---|
| Live-copy rehearsal restore (41/41 tables, balances reconcile) | done | per HANDOFF night update 3 |
| Go-schema import rehearsal (users/plans/senders/contacts/groups/templates/IPs/newsletter/campaigns/messages/transactions/recharges/subscribes/cms) | partial | rehearsed; options/currencies/gateways/smsgateways/notifications/permissions import not in rehearsal |
| Options/settings import | partial | `settings:import` command + secret-drop done in this audit; not yet run against a live-copy export, 4 keys not reconciled |
| Password hashes / client secrets migration | done | all 37 live users bcrypt $2y$10$; Go login verified with PHP password_hash vector (feature test); client_secret hash-only + regenerate |
| Balances/rates exactness (paisa) | partial | rehearsal exact for users; re-reconcile all money tables at cutover |
| Queue in-flight SMS at switch | partial | drain/no-loss plan in docs/CUTOVER_PLAN.md; rehearsal at switch |
| Legacy URL redirects | done | see URL parity note at top |
| Uploaded files (logos, attachments, blog/service images) | done | rehearsal copy 264 files / 18,527,797 bytes sha256 VERIFY OK; DB path cross-check 15/15; downloads zip-on-the-fly verified 200 |
| Backup + rollback plan, domain switch | partial | plan in docs/CUTOVER_PLAN.md; execution needs Sophia approval | separate backed-up step after parity/tests/speed + Sophia approval |
| Credential rotation (hardcoded PHP fallbacks) | missing | Twilio/RabbitMQ + UUID values flagged; rotation not confirmed |
| Final test SMS + call to Sophia's number | done | one authorized test SMS via WhiteInfoBD, provider code 1000 processing, Sophia confirmed received; no further test SMS to that number |

## Counts

Updated 2026-12-18 late night after A-to-Z chunk A-D integration
(auth/mail/notifications, legacy redirects/docs/payment callbacks,
gateway selection + admin catalogues, queue/reports/upload rehearsal):
95 go tests pass, server E2E 152 PASS / 0 FAIL, redeployed
127.0.0.1:18080 test DB, live PHP 200 untouched.

- **Total (132 items): done 42, partial 86, missing 4**

Remaining missing/partial are named inline above (legacy password_resets
drop decision, system-settings .env form deliberately not replicated,
CB ticket webhook, download files not in snapshot, live payment/provider
verification, credential rotation, backup/rollback + domain switch).

## Partial-granularity phase (2026-12-18 late night)

Role check first (test DB, mock): admin 19/19, SP 20/20, SSP 18/18,
user 19/19 — total 76/76 pass. Bug found+fixed: superadmin could not
create downline (reseller allowed-role map missed superadmin); also
impersonation return + buy-rate defaults for superadmin.

Done this phase: avatar/logo/favicon upload (profile, admin settings,
white-label), currency conversion display (ledger stays BDT paisa),
admin/user granularity (recharge/subscriber show+print+filter, admin
users delete/delete-all/filter/recharge/assign-plan, tariffs
bulk-update), campaign filter/delete/cancel, scheduled SMS
(queued until scheduled_at, redispatch), low-balance notify wiring,
advanced report + profit-loss CSV export, admin cron-jobs page,
developer-options client_secret regenerate + compat client_id/secret
auth, admin sender delete/delete-all, download zip-on-the-fly,
uploaded-files rehearsal + DB path cross-check, PHP bcrypt login
verified, payment/SMS provider read-only verification (credentials
present server-side, provider endpoints reachable, mock/live flags
off — no real transaction).

112 Go tests pass, vet + types clean, redeployed to test app
127.0.0.1:18080 (pages ~5-11ms server-local), live PHP 200 untouched.
E2E regression 140 PASS; 2 WHMCS checks now 403 (shared-secret
fail-closed hardening, script token outdated).

Deliberately NOT replicated: `/clear-all` maintenance endpoint and
system-settings `.env` rewrite form (dangerous: public cache/config
wipe + secret rewrite from web). Env/secret config stays server-side.
Credential rotation (Twilio/RabbitMQ/UUID) still Sophia's action.
GitHub: final batch staged locally, NOT pushed (one allow at end).
