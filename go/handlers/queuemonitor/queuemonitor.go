// Package queuemonitor is the live SMS queue monitor with actions
// (PHP User/Admin/SP/SSP QueueMonitorController parity, consolidated).
//
// Scoping (PHP QueueMonitorService::getScopedUserIds): admin = global,
// SP = self + SSPs + their customers, SSP = self + children,
// customer = self only. Message status mapping: PHP "pending" is Go
// "queued"; cancelled messages get status "cancelled" and are never
// dispatched (jobs.SendSmsJob only sends "queued"). Like PHP, cancel
// does not refund the already-debited balance.
//
// Admin-only operational actions (failed_jobs retry/flush, queue
// purge) check the admin role inside the handler as well as via route
// middleware, so a mis-wired route cannot expose them.
package queuemonitor

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

// retryableStatuses are message states a retry may re-queue (PHP:
// failed/rejected/undelivered; Go folds rejected into failed/undelivered).
var retryableStatuses = []string{"failed", "undelivered", "cancelled"}

// purgeableQueues mirrors the PHP purge allow-list, plus Go's "default".
var purgeableQueues = map[string]bool{
	"sms": true, "sms_dispatch_queue": true, "test_queue": true, "default": true,
}

type filters struct {
	Status       string `json:"status"`
	FilterUserID int64  `json:"filter_user_id"`
}

// Index renders the monitor page (scoped counts + recent queued/failed
// messages). JSON callers get the same payload as Data.
func Index(r *web.Request) *web.Response {
	payload, resp := scopedPayload(r)
	if resp != nil {
		return resp
	}
	if r.ExpectsJSON() {
		return web.JSON(payload)
	}
	base := "/queue-monitor"
	if strings.HasPrefix(r.URL.Path, "/reseller/") {
		base = "/reseller/queue-monitor"
	} else if strings.HasPrefix(r.URL.Path, "/admin/") {
		base = "/admin/queue-monitor"
	}
	payload["base"] = base
	return inertia.Render("QueueMonitor", inertia.Props{"queue": payload})
}

// Data is the live polling endpoint (PHP queue-monitor/data).
func Data(r *web.Request) *web.Response {
	payload, resp := scopedPayload(r)
	if resp != nil {
		return resp
	}
	return web.JSON(payload)
}

func scopedPayload(r *web.Request) (map[string]any, *web.Response) {
	actor := models.CurrentUser(r)
	f, err := r.Query[filters]()
	if err != nil {
		return nil, web.Fail(err)
	}
	ids, all, err := models.ScopedUserIDs(r, actor)
	if err != nil {
		return nil, web.Fail(err)
	}
	// PHP user monitor: asking for another user's queue is a 403.
	if f.FilterUserID > 0 {
		ok, err := models.InScope(r, actor, f.FilterUserID)
		if err != nil {
			return nil, web.Fail(err)
		}
		if !ok {
			return nil, web.Abort(http.StatusForbidden)
		}
		ids, all = []int64{f.FilterUserID}, false
	}

	counts := map[string]int64{}
	for _, status := range []string{"queued", "sent", "delivered", "failed", "undelivered", "cancelled"} {
		q := model.Query[models.Message]().WhereEq("status", status)
		if !all {
			q = q.WhereIn("user_id", ids)
		}
		n, err := q.Count(r)
		if err != nil {
			return nil, web.Fail(err)
		}
		counts[status] = int64(n)
	}

	recent := model.Query[models.Message]().With("user")
	if !all {
		recent = recent.WhereIn("user_id", ids)
	}
	if f.Status != "" {
		recent = recent.WhereEq("status", f.Status)
	} else {
		recent = recent.WhereIn("status", []string{"queued", "failed", "undelivered"})
	}
	messages, err := recent.Latest().Latest("id").Limit(25).Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}

	// KPI helpers for the monitor header (PHP LIVE panel): delivery
	// rate over finished messages and a last-minute throughput rate.
	finished := counts["delivered"] + counts["failed"] + counts["undelivered"]
	deliveryRate := 0.0
	if finished > 0 {
		deliveryRate = float64(counts["delivered"]) / float64(finished) * 100
	}
	recentQ := model.Query[models.Message]().
		Where("created_at", ">=", time.Now().Add(-time.Minute))
	if !all {
		recentQ = recentQ.WhereIn("user_id", ids)
	}
	lastMinute, _ := recentQ.Count(r)

	// Downline selector options (self + scoped users, not for admin
	// global view where the list would be the whole platform).
	type scopeUser struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
		Role string `json:"role"`
	}
	scopeUsers := []scopeUser{}
	if !all && len(ids) > 1 {
		anyIDs := make([]any, 0, len(ids))
		for _, id := range ids {
			anyIDs = append(anyIDs, id)
		}
		if rows, err := model.Query[models.User]().
			WhereIn("id", anyIDs).OrderBy("id").Limit(500).Get(r); err == nil {
			for _, u := range rows {
				scopeUsers = append(scopeUsers, scopeUser{u.ID, u.Name, string(u.Role)})
			}
		}
	}

	payload := map[string]any{
		"success":        true,
		"timestamp":      time.Now().Format("15:04:05"),
		"counts":         counts,
		"messages":       messages,
		"scope":          map[string]any{"all": all, "user_ids": ids},
		"role":           string(actor.Role),
		"delivery_rate":  deliveryRate,
		"tps":            float64(lastMinute) / 60.0,
		"scope_users":    scopeUsers,
		"filter_user_id": f.FilterUserID,
	}
	if actor.IsAdmin() {
		jobsPending, err := db.Table("jobs").WhereNull("reserved_at").Count(r)
		if err != nil {
			return nil, web.Fail(err)
		}
		jobsReserved, err := db.Table("jobs").WhereNotNull("reserved_at").Count(r)
		if err != nil {
			return nil, web.Fail(err)
		}
		failedJobs, err := db.Table("failed_jobs").Count(r)
		if err != nil {
			return nil, web.Fail(err)
		}
		payload["jobs"] = map[string]any{
			"pending": jobsPending, "reserved": jobsReserved, "failed": failedJobs,
		}
	}
	return payload, nil
}

// Inspect returns one in-scope user's queue drill-down (PHP
// queue-monitor/inspect/{id} + customer-queue/{id}, consolidated).
func Inspect(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	targetID, err := strconv.ParseInt(r.PathValue("user"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	ok, err := models.InScope(r, actor, targetID)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return jsonFail(http.StatusForbidden, "Unauthorized downline account access.")
	}
	target, err := model.Find[models.User](r, targetID)
	if err != nil {
		return jsonFail(http.StatusNotFound, "User not found.")
	}
	status := r.URL.Query().Get("status")
	counts := map[string]int64{}
	for _, s := range []string{"queued", "sent", "delivered", "failed", "undelivered", "cancelled"} {
		n, err := model.Query[models.Message]().
			WhereEq("user_id", targetID).WhereEq("status", s).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		counts[s] = int64(n)
	}
	q := model.Query[models.Message]().WhereEq("user_id", targetID)
	if status != "" {
		q = q.WhereEq("status", status)
	} else {
		q = q.WhereIn("status", []string{"queued", "failed", "undelivered"})
	}
	messages, err := q.Latest().Latest("id").Limit(25).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"success": true,
		"data": map[string]any{
			"user":     map[string]any{"id": target.ID, "name": target.Name, "role": target.Role},
			"counts":   counts,
			"messages": messages,
		},
	})
}

// CancelSms cancels one queued message in scope (PHP sms/cancel/{id},
// cancel-sms/{id}).
func CancelSms(r *web.Request) *web.Response {
	msg, resp := scopedMessage(r, "message")
	if resp != nil {
		return resp
	}
	if msg.Status != "queued" {
		return jsonFail(http.StatusBadRequest, "SMS is no longer pending in queue.")
	}
	msg.Status = "cancelled"
	if err := model.Save(r, &msg); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"success": true, "message": "SMS cancelled successfully.", "id": msg.ID,
	})
}

// CancelPending cancels every queued message in scope; with a {user}
// path value it targets that in-scope customer (PHP cancel-pending /
// cancel-customer-pending/{id}).
func CancelPending(r *web.Request) *web.Response {
	ids, all, resp := targetScope(r)
	if resp != nil {
		return resp
	}
	q := model.Query[models.Message]().WhereEq("status", "queued")
	if !all {
		q = q.WhereIn("user_id", ids)
	}
	n, err := q.Update(r, db.Values{"status": "cancelled", "updated_at": time.Now()})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"success": true, "cancelled_count": n,
		"message": "Pending SMS messages cancelled.",
	})
}

// CancelCampaign cancels queued messages of one in-scope campaign
// (PHP cancel-campaign/{id}).
func CancelCampaign(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	campaignID, err := strconv.ParseInt(r.PathValue("campaign"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	campaign, err := model.Find[models.Campaign](r, campaignID)
	if err != nil {
		return jsonFail(http.StatusNotFound, "Campaign not found.")
	}
	ok, err := models.InScope(r, actor, campaign.UserID)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return jsonFail(http.StatusForbidden, "Unauthorized access or campaign not found.")
	}
	n, err := model.Query[models.Message]().
		WhereEq("campaign_id", campaign.ID).WhereEq("status", "queued").
		Update(r, db.Values{"status": "cancelled", "updated_at": time.Now()})
	if err != nil {
		return web.Fail(err)
	}
	if campaign.Status == "queued" {
		campaign.Status = "cancelled"
		if err := model.Save(r, &campaign); err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(map[string]any{
		"success": true, "cancelled_count": n,
		"message": "Campaign pending SMS cancelled.",
	})
}

// RetrySms re-queues one failed/undelivered/cancelled message in scope
// and dispatches its send job (PHP sms/retry/{id}, retry-sms/{id}).
// Under the mock gateway this never sends a real SMS.
func RetrySms(r *web.Request) *web.Response {
	msg, resp := scopedMessage(r, "message")
	if resp != nil {
		return resp
	}
	if !contains(retryableStatuses, msg.Status) {
		return jsonFail(http.StatusBadRequest, "SMS message not eligible for retry.")
	}
	if err := requeue(r, &msg); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"success": true, "message": "SMS re-queued successfully.", "id": msg.ID,
	})
}

// RetryFailedSms re-queues every failed/undelivered message in scope;
// with a {user} path value it targets that in-scope customer (PHP
// retry-failed / retry-customer-failed/{id}). Capped at 500 per call.
func RetryFailedSms(r *web.Request) *web.Response {
	ids, all, resp := targetScope(r)
	if resp != nil {
		return resp
	}
	q := model.Query[models.Message]().WhereIn("status", []string{"failed", "undelivered"})
	if !all {
		q = q.WhereIn("user_id", ids)
	}
	messages, err := q.OrderBy("id").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	retried := 0
	for i := range messages {
		if err := requeue(r, &messages[i]); err != nil {
			return web.Fail(err)
		}
		retried++
	}
	return web.JSON(map[string]any{
		"success": true, "retried_count": retried,
		"message": "Failed SMS messages re-queued.",
	})
}

func requeue(r *web.Request, msg *models.Message) error {
	msg.Status = "queued"
	msg.Error = nil
	if err := model.Save(r, msg); err != nil {
		return err
	}
	_, err := queue.Dispatch(r, jobs.SendSmsJob{MessageID: msg.ID})
	return err
}

// ---------- Admin-only operational actions ----------

type failedJobRow struct {
	ID         int64     `db:"id" json:"id"`
	JobID      string    `db:"job_id" json:"job_id"`
	Connection string    `db:"connection" json:"connection"`
	Queue      string    `db:"queue" json:"queue"`
	Payload    string    `db:"payload" json:"-"`
	Error      string    `db:"error" json:"error"`
	FailedAt   time.Time `db:"failed_at" json:"failed_at"`
}

// FailedJobs lists failed_jobs rows (admin; payload withheld).
func FailedJobs(r *web.Request) *web.Response {
	if resp := requireAdmin(r); resp != nil {
		return resp
	}
	rows, err := db.Table("failed_jobs").
		Select("id", "job_id", "connection", "queue", "payload", "error", "failed_at").
		OrderByDesc("id").Limit(100).Get[failedJobRow](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"success": true, "failed_jobs": rows})
}

// RetryFailedJob moves one failed job (by row id or job_id, or "all")
// back onto the jobs table (PHP retry-failed/{id?}; Laravel
// queue:retry semantics for the database driver).
func RetryFailedJob(r *web.Request) *web.Response {
	if resp := requireAdmin(r); resp != nil {
		return resp
	}
	id := strings.TrimSpace(r.PathValue("job"))
	if id == "" {
		id = strings.TrimSpace(r.FormValue("id"))
	}
	q := db.Table("failed_jobs").
		Select("id", "job_id", "connection", "queue", "payload", "error", "failed_at").
		OrderBy("id").Limit(500)
	if id != "" && id != "all" {
		if numeric, err := strconv.ParseInt(id, 10, 64); err == nil {
			q = q.WhereEq("id", numeric)
		} else {
			q = q.WhereEq("job_id", id)
		}
	}
	rows, err := q.Get[failedJobRow](r)
	if err != nil {
		return web.Fail(err)
	}
	if len(rows) == 0 {
		return jsonFail(http.StatusNotFound, "Failed job not found.")
	}
	now := time.Now()
	for _, row := range rows {
		if err := db.Table("jobs").Insert(r, db.Values{
			"queue": row.Queue, "payload": row.Payload, "attempts": 0,
			"reserved_at": nil, "available_at": now, "created_at": now,
		}); err != nil {
			return web.Fail(err)
		}
		if _, err := db.Table("failed_jobs").WhereEq("id", row.ID).Delete(r); err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(map[string]any{
		"success": true, "retried_count": len(rows),
		"message": "Failed job(s) re-queued successfully.",
	})
}

// FlushFailed clears failed_jobs (admin; PHP flush-failed).
func FlushFailed(r *web.Request) *web.Response {
	if resp := requireAdmin(r); resp != nil {
		return resp
	}
	n, err := db.Table("failed_jobs").Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"success": true, "flushed_count": n, "message": "Failed jobs table cleared.",
	})
}

// PurgeQueue deletes waiting (unreserved) jobs from one allow-listed
// queue (admin; PHP purge/{queue}).
func PurgeQueue(r *web.Request) *web.Response {
	if resp := requireAdmin(r); resp != nil {
		return resp
	}
	name := r.PathValue("queue")
	if !purgeableQueues[name] {
		return jsonFail(http.StatusBadRequest, "Invalid queue selected.")
	}
	n, err := db.Table("jobs").
		WhereEq("queue", name).WhereNull("reserved_at").Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"success": true, "purged_count": n, "queue": name,
		"message": "Queue purged successfully.",
	})
}

// ---------- helpers ----------

func requireAdmin(r *web.Request) *web.Response {
	if !models.CurrentUser(r).IsAdmin() {
		return web.Abort(http.StatusForbidden)
	}
	return nil
}

// scopedMessage loads the routed message only if its owner is in scope.
func scopedMessage(r *web.Request, param string) (models.Message, *web.Response) {
	actor := models.CurrentUser(r)
	id, err := strconv.ParseInt(r.PathValue(param), 10, 64)
	if err != nil {
		return models.Message{}, web.Abort(http.StatusNotFound)
	}
	msg, err := model.Find[models.Message](r, id)
	if err != nil {
		return models.Message{}, jsonFail(http.StatusNotFound, "SMS message not found.")
	}
	ok, err := models.InScope(r, actor, msg.UserID)
	if err != nil {
		return models.Message{}, web.Fail(err)
	}
	if !ok {
		return models.Message{}, jsonFail(http.StatusForbidden, "Unauthorized access or SMS not found.")
	}
	return msg, nil
}

// targetScope resolves the user set for bulk actions: an optional
// {user} path value (must be in scope) or the actor's whole scope.
func targetScope(r *web.Request) (ids []int64, all bool, resp *web.Response) {
	actor := models.CurrentUser(r)
	if raw := r.PathValue("user"); raw != "" {
		targetID, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, false, web.Abort(http.StatusNotFound)
		}
		ok, err := models.InScope(r, actor, targetID)
		if err != nil {
			return nil, false, web.Fail(err)
		}
		if !ok {
			return nil, false, jsonFail(http.StatusForbidden, "Unauthorized downline account access.")
		}
		return []int64{targetID}, false, nil
	}
	ids, all, err := models.ScopedUserIDs(r, actor)
	if err != nil {
		return nil, false, web.Fail(err)
	}
	return ids, all, nil
}

func jsonFail(status int, message string) *web.Response {
	return web.JSON(map[string]any{"success": false, "message": message}).WithStatus(status)
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}
