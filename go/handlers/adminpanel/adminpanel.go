// Package adminpanel holds the remaining admin-panel sections that the
// PHP app exposes under /admin: sender-IP whitelist management, the
// global inbox, the users list, and a read-only queue monitor. Every
// route is guarded by permissions.Admin(...) middleware in routes/web.go
// (PHP: `admin` role middleware + spatie `permission:...`), so handlers
// here assume an authorized admin.
package adminpanel

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// ---------- Admin sender IPs (PHP Admin\SoftcentsSenderIpController) ----------

type senderIPFilters struct {
	Search string `json:"search"`
	UserID int64  `json:"user_id"`
	Status string `json:"status"` // "", "0", "1"
}

// SenderIPs lists every user's whitelist rows with owner, searchable by
// IP/note or owner name/email/phone/username (PHP parity), filterable by
// user_id and status, paginated 20.
func SenderIPs(r *web.Request) *web.Response {
	filters, err := r.Query[senderIPFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.SenderIP]().With("user")
	if filters.UserID > 0 {
		query = query.WhereEq("user_id", filters.UserID)
	}
	if filters.Status == "0" || filters.Status == "1" {
		query = query.WhereEq("status", filters.Status == "1")
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		ownerIDs, err := matchingUserIDs(r, search)
		if err != nil {
			return web.Fail(err)
		}
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.SenderIP]) *model.Builder[models.SenderIP] {
			q = q.WhereLike("ip_address", pattern, false).
				OrWhereLike("note", pattern, false)
			if len(ownerIDs) > 0 {
				q = q.OrWhereGroup(func(q *model.Builder[models.SenderIP]) *model.Builder[models.SenderIP] {
					return q.WhereIn("user_id", ownerIDs)
				})
			}
			return q
		})
	}
	ips, err := query.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	users, err := model.Query[models.User]().
		WhereEq("status", "active").OrderBy("name").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminSenderIps", inertia.Props{
		"ips": ips, "users": users,
		"search": filters.Search, "user_id": filters.UserID, "status": filters.Status,
	})
}

type senderIPForm struct {
	UserID    int64  `json:"user_id"`
	IPAddress string `json:"ip_address"`
	Note      string `json:"note"`
}

func (f *senderIPForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required),
		rule.Field(&f.IPAddress, rule.Required, rule.Max(50)),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

// SenderIPStore adds a whitelist row for any user (admin side). Same
// validation as PHP: valid IPv4/IPv6, IPv4 CIDR, or "*"; duplicates for
// the same user are rejected.
func SenderIPStore(r *web.Request) *web.Response {
	form, err := r.Validate[senderIPForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := model.Find[models.User](r, form.UserID); err != nil {
		return web.Back().WithError("user_id", "User not found.")
	}
	ip := strings.TrimSpace(form.IPAddress)
	if !validWhitelistIP(ip) {
		return web.Back().WithError("ip_address",
			"Enter a valid IPv4 or IPv6 address or CIDR subnet.")
	}
	existing, err := model.Query[models.SenderIP]().
		WhereEq("user_id", form.UserID).WhereEq("ip_address", ip).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if existing > 0 {
		return web.Back().WithError("ip_address",
			"This IP is already in this user's whitelist.")
	}
	browser := "Admin Console"
	row := models.SenderIP{
		UserID: form.UserID, IPAddress: ip, Note: &form.Note,
		Status: true, Browser: &browser,
	}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Whitelisted IP added.")
	return web.Back()
}

func validWhitelistIP(ip string) bool {
	if ip == "*" {
		return true
	}
	if net.ParseIP(ip) != nil {
		return true
	}
	// IPv4 CIDR only (PHP rejects IPv6 CIDR).
	parsed, network, err := net.ParseCIDR(ip)
	return err == nil && parsed.To4() != nil && network.IP.To4() != nil
}

// SenderIPToggle flips one row's status (any owner).
func SenderIPToggle(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.SenderIP](r, "ip")
	if err != nil {
		return web.Fail(err)
	}
	row.Status = !row.Status
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "status": row.Status,
			"message": "Status updated successfully.",
		})
	}
	inertia.Flash(r, "toast", "IP status changed.")
	return web.Back()
}

// SenderIPDestroy deletes one row (any owner).
func SenderIPDestroy(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.SenderIP](r, "ip")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "IP deleted.")
	return web.Back()
}

type idsForm struct {
	IDs []int64 `json:"ids"`
}

func (f *idsForm) Rules() validation.Rules { return validation.For(f) }

// SenderIPDeleteAll deletes the selected rows (PHP deleteAll: unscoped,
// empty selection is a 400 for JSON callers).
func SenderIPDeleteAll(r *web.Request) *web.Response {
	form, err := r.Validate[idsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.IDs) == 0 {
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{
				"success": false, "message": "No items selected.",
			}).WithStatus(http.StatusBadRequest)
		}
		return web.Back().WithError("ids", "No IP selected.")
	}
	if _, err := model.Query[models.SenderIP]().WhereIn("id", form.IDs).Delete(r); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "message": "Selected IPs removed successfully.",
		})
	}
	inertia.Flash(r, "toast", "Selected IPs deleted.")
	return web.Back()
}

// ---------- Admin inbox (PHP Admin\InboxController) ----------

type inboxFilters struct {
	Search string `json:"search"`
	Status string `json:"status"` // "", "read", "unread"
	Date   string `json:"date"`   // YYYY-MM-DD on received_at
}

// Inbox lists all incoming messages with owner, searchable, with global
// total/unread counts (PHP admin parity).
func Inbox(r *web.Request) *web.Response {
	filters, err := r.Query[inboxFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.InboxMessage]().With("user")
	switch filters.Status {
	case "unread":
		query = query.WhereEq("is_read", false)
	case "read":
		query = query.WhereEq("is_read", true)
	}
	if day, err := time.Parse("2006-01-02", filters.Date); err == nil {
		query = query.WhereBetween("received_at", day, day.Add(24*time.Hour-time.Second))
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		ownerIDs, err := matchingUserIDs(r, search)
		if err != nil {
			return web.Fail(err)
		}
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.InboxMessage]) *model.Builder[models.InboxMessage] {
			q = q.WhereLike("sender", pattern, false).
				OrWhereLike("receiver", pattern, false).
				OrWhereLike("message", pattern, false)
			if len(ownerIDs) > 0 {
				q = q.OrWhereGroup(func(q *model.Builder[models.InboxMessage]) *model.Builder[models.InboxMessage] {
					return q.WhereIn("user_id", ownerIDs)
				})
			}
			return q
		})
	}
	messages, err := query.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	total, err := model.Query[models.InboxMessage]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	unread, err := model.Query[models.InboxMessage]().WhereEq("is_read", false).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminInbox", inertia.Props{
		"messages": messages, "total": total, "unread": unread,
		"search": filters.Search, "status": filters.Status, "date": filters.Date,
		"gateway_name": services.From(r).GatewayName,
	})
}

// InboxMarkRead marks one message read (unscoped, admin).
func InboxMarkRead(r *web.Request) *web.Response {
	msg, err := model.FromRoute[models.InboxMessage](r, "message")
	if err != nil {
		return web.Fail(err)
	}
	msg.IsRead = true
	if err := model.Save(r, &msg); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true})
	}
	return web.Back()
}

// InboxMarkAllRead marks every message read (global, admin).
func InboxMarkAllRead(r *web.Request) *web.Response {
	if _, err := model.Query[models.InboxMessage]().
		WhereEq("is_read", false).
		Update(r, db.Values{"is_read": true}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "All messages marked as read.")
	return web.Back()
}

// InboxDestroy deletes one message (unscoped, admin).
func InboxDestroy(r *web.Request) *web.Response {
	msg, err := model.FromRoute[models.InboxMessage](r, "message")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &msg); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Incoming message deleted.")
	return web.Back()
}

// InboxSync is the PHP sync-anbernet endpoint: poll the resolved
// gateway for incoming messages and insert new ones with dedupe
// (services.SyncInbox). Under the mock gateway this is a local no-op
// reporting zero; a driver that is not live-enabled/configured or has
// no incoming poll API fails closed with 503 instead of pretending to
// sync. It only makes a network call for a live-enabled driver.
func InboxSync(r *web.Request) *web.Response {
	sel := services.From(r).ResolveGateway(r)
	result, err := services.SyncInbox(r, sel)
	if err != nil {
		message := "Inbox sync failed (gateway: " + sel.Name + "): " + err.Error()
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{
				"success": false, "message": message, "gateway": sel.Name,
			}).WithStatus(http.StatusServiceUnavailable)
		}
		return web.Back().WithError("sync", message)
	}
	message := "Inbox synced: " + strconv.Itoa(result.Inserted) +
		" new message(s) (" + strconv.Itoa(result.Fetched) + " in total)."
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "message": message, "gateway": sel.Name,
			"count": result.Inserted, "total": result.Fetched,
			"duplicates": result.Duplicates,
		})
	}
	inertia.Flash(r, "toast", message)
	return web.Back()
}

// ---------- Admin users (PHP Admin user list) ----------

type userFilters struct {
	Search     string `json:"search"`
	Role       string `json:"role"`
	Status     string `json:"status"`
	LowBalance string `json:"low_balance"` // "1" = balance below ৳100 (PHP hidden filter)
}

// Users lists/searches all accounts (name/email/phone/username, role and
// status filters), paginated 20.
func Users(r *web.Request) *web.Response {
	filters, err := r.Query[userFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.User]()
	if filters.Role == "customer" || filters.Role == "user" {
		// PHP stored customers as role "user"; Go stores "customer".
		// Accept both so legacy-imported rows never vanish from the list.
		query = query.WhereIn("role", []string{"customer", "user"})
	} else if filters.Role != "" {
		query = query.WhereEq("role", filters.Role)
	}
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("email", pattern, false).
				OrWhereLike("phone", pattern, false).
				OrWhereLike("username", pattern, false)
		})
	}
	if filters.LowBalance == "1" {
		query = query.Where("balance_paisa", "<", 10000)
	}
	users, err := query.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	// Parent names for the Reseller column + plans for the Assign Plan
	// modal (PHP users/index + assign-plan-modal).
	parents, err := model.Query[models.User]().
		WhereIn("role", []string{"superadmin", "admin", "sp", "ssp"}).
		OrderBy("name").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	plans, err := model.Query[models.Plan]().WhereEq("status", true).
		OrderBy("title").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminUsers", inertia.Props{
		"users": users, "search": filters.Search,
		"role": filters.Role, "status": filters.Status,
		"low_balance": filters.LowBalance,
		"parents":     parents, "plans": plans,
	})
}

// UserToggleStatus flips an account between active and suspend. Admins
// cannot suspend themselves or another admin/superadmin from here.
func UserToggleStatus(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	target, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if target.ID == actor.ID || target.IsAdmin() {
		return web.Abort(http.StatusForbidden)
	}
	if target.Status == "active" {
		target.Status = "suspend"
	} else {
		target.Status = "active"
	}
	if err := model.Save(r, &target); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "User status changed: "+target.Status)
	return web.Back()
}

// ---------- Queue monitor (read-only) ----------

type queueRow struct {
	Queue string `db:"queue" json:"queue"`
	Total int64  `db:"total" json:"total"`
}

// QueueMonitor shows pending/reserved/failed job counts per queue.
// Read-only by design: retry/flush/purge actions from the PHP monitor
// are operational and intentionally not exposed here yet.
func QueueMonitor(r *web.Request) *web.Response {
	stats, err := queueStats(r)
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(stats)
	}
	return inertia.Render("AdminQueue", inertia.Props{"stats": stats})
}

func queueStats(r *web.Request) (map[string]any, error) {
	now := time.Now()
	pending, err := db.Table("jobs").WhereNull("reserved_at").
		Where("available_at", "<=", now).Count(r)
	if err != nil {
		return nil, err
	}
	delayed, err := db.Table("jobs").WhereNull("reserved_at").
		Where("available_at", ">", now).Count(r)
	if err != nil {
		return nil, err
	}
	reserved, err := db.Table("jobs").WhereNotNull("reserved_at").Count(r)
	if err != nil {
		return nil, err
	}
	failed, err := db.Table("failed_jobs").Count(r)
	if err != nil {
		return nil, err
	}
	byQueue, err := db.Table("jobs").
		Select("queue").SelectRaw("COUNT(*) AS total").
		GroupBy("queue").OrderBy("queue").
		Get[queueRow](r)
	if err != nil {
		return nil, err
	}
	queuedMessages, err := model.Query[models.Message]().
		WhereEq("status", "queued").Count(r)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"pending":         pending,
		"delayed":         delayed,
		"reserved":        reserved,
		"failed":          failed,
		"by_queue":        byQueue,
		"queued_messages": queuedMessages,
		"gateway_name":    services.From(r).GatewayName,
	}, nil
}

// matchingUserIDs finds users whose name/email/phone/username contain
// search (a leading @ is stripped for the username match, PHP parity).
func matchingUserIDs(r *web.Request, search string) ([]int64, error) {
	pattern := "%" + search + "%"
	usernamePattern := "%" + strings.TrimPrefix(search, "@") + "%"
	users, err := model.Query[models.User]().
		WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("email", pattern, false).
				OrWhereLike("phone", pattern, false).
				OrWhereLike("username", usernamePattern, false)
		}).
		Limit(500).Get(r)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(users))
	for _, user := range users {
		ids = append(ids, user.ID)
	}
	return ids, nil
}
