# ARCHITECTURE

> Go core scaffold based on public inventory (2026-12-18). Live PHP inventoried
> read-only 2026-12-18 evening — see "Live PHP (verified)" below; parity gaps listed.

## Live PHP (verified 2026-12-18, read-only SSH)
- Server webs11: Debian 13, aaPanel, nginx 1.28.3, PHP 8.2.36, PostgreSQL 18.7,
  Redis, RabbitMQ queue (supervisor `sms_sc_queue`, SendSmsJob), file cache/session.
  Go/Node NOT installed yet. Alias domain sms.oztor.com → same app.
- Laravel 10.50.2 at /www/wwwroot/sms.softcents.com: 28 models, 104 controllers
  (Admin 36 / User 25 / SP 11 / SSP 10 / Auth 6 / Api 4), 267 views, 41 migrations,
  41 live tables, ~358 routes. spatie permission roles (4 roles, 83 permissions):
  admin + SP + SSP reseller tiers + user.
- Tables: users, sms, campaigns, campaign_sms, contacts, groups, senderids,
  sender_ips, smsgateways, gateways, gateway_types, plans, plan_subscribes,
  recharges, transactions, piprapay_transactions, templates, inbox_messages,
  support_tickets(+replies), blogs, comments, faqs, services, testimonials,
  newsletters, currencies, options, notifications + framework/permission tables.
- Gateway drivers: Anbernet, WhiteInfoBD, Sys, Panel (+ tzsk: Twilio/Kavenegar/
  Melipayamak/Clockwork/SmsGatewayMe). Payments: PipraPay, SSLCommerz + 14 intl.
- Extra surfaces: BulkSmsBd + SmsPanel compatibility APIs, WHMCS provisioning API,
  incoming-SMS webhook, SSO, impersonation, reseller profit, queue monitor,
  report analytics, IP whitelist, CB ticket sync, cron schedule/status routes.

## Public site (verified 2026-12-18, all 200, nginx)
`/`, `/login` (email/username+password), `/register` (2-step), `/about-us`,
`/contact-us`, `/blogs`, `/privacy`, `/refund`, `/term/services`, `/services/1-3`,
`?lang=bn|en`. Packages: Starter 500৳ (non-masking 0.40 / masking 0.80 per SMS),
Basic 1,250৳ (0.39/0.75), Standard 2,500৳ (0.37/0.70), Business 5,000৳ (0.35/0.65).
Features advertised: sender ID, inbox, HTTP API, OTP, delivery report,
file/dynamic/group SMS, bKash auto payment, MNP charge, gateway routing.

## Go modules (target)
auth (session, role admin/customer), dashboard, SMS send (single/bulk/campaign),
contacts & groups, sender IDs, reports/DLR, HTTP API (API-key auth), packages &
balance ledger, payments (bKash — stub until approved), admin overview.
SMS core: GSM-7/UCS-2 (Bangla) segment counting, BD number validation (8801…),
per-segment cost, balance check + ledger deduction, gateway interface (mock default).

## DB tables (Go scaffold, indexes + pagination on lists)
users (role, balance), sender_ids, contacts, contact_groups (+pivot), campaigns,
messages (DLR status, cost, segments), packages, transactions (ledger), api_keys.
Relationships: user 1-n sender_ids/contacts/campaigns/messages/transactions/api_keys;
campaign 1-n messages; contact n-n contact_groups.

## SMS / DLR flow
Send request → validate numbers → count segments → cost = segments × rate →
balance check → ledger deduction → gateway.Send (mock in dev/test) → messages row
(status queued/sent) → provider DLR webhook `POST /api/dlr` (shared-secret header,
updates status only) → reports read messages with pagination + indexes.
Real gateway provider: TBD from live PHP inventory; implementing it needs approval.
