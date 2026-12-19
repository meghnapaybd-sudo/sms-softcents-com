# CUTOVER PLAN — sms.softcents.com PHP → Go (no customer impact)

Status: plan only. No switch without Sophia's explicit approval.
Live PHP keeps serving until every gate below passes.

## Gates before switch
1. A-to-Z checklist: no missing except deliberate decisions
   (system-settings .env form, legacy password_resets drop, /clear-all).
2. Full test suite + new-test-user E2E pass on the server test DB.
3. Speed: Go pages faster than PHP on the same host (measured, not claimed).
4. Data rehearsal reconciled: every live table row count + balance totals
   match the Go-schema import; uploaded files (177 files, ~16.2 MiB)
   copied with sha256 manifest verified.
5. Credentials wired server-side only; hardcoded PHP fallback credentials
   rotated by Sophia.

## Queue drain (no SMS lost)
1. Announce a quiet window; keep PHP site up.
2. Pause new campaign dispatch in PHP (queue worker keeps draining
   RabbitMQ until jobs table/queue is empty or only future-scheduled).
3. Export in-flight/queued SMS rows; import into Go `messages` as
   `queued` with original sender/recipient/body/cost; Go queue worker
   (database queue, mock until live flag) picks them up after switch.
4. Verify counts: PHP queued = Go queued; balance debits already taken
   in PHP are not taken again (import marks them prepaid).
5. DLR webhooks: provider callback URL switches with the domain;
   in-flight provider IDs are imported so late DLRs still match.

## Backup + rollback
- Before switch: full live DB dump + uploaded-files tarball + nginx
  vhost copy, stored on-server outside web root, checksums recorded.
- Switch = nginx vhost upstream change to the Go app (127.0.0.1:18080)
  only; PHP app and DB stay intact and running.
- Rollback = restore the previous nginx vhost + reload (seconds);
  Go-side writes during the window are exported back if rollback happens
  after real traffic (reconcile messages/transactions by ID).
- PHP removal is a separate later step, only after a stable period.

## Verification after switch
- Home/login/dashboard/send (mock first, then live flag), API compat
  send + balance, DLR webhook, payment webhook fail-closed check,
  one authorized test SMS to Sophia's number only if she asks again.
- Watch error logs + queue depth for the first hours; rollback on any
  customer-facing failure.
