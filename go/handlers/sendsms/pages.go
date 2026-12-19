package sendsms

// Separate Quick SMS / Group SMS / Bulk SMS pages, mirroring the legacy
// PHP panel (users/quick-sms, users/group-sms, users/bulk-sms) where each
// is its own page and form. All three dispatch through actions.SendSMS
// (mock gateway by default, balance debited up front exactly like /send);
// the campaign source keeps the PHP report split: quick = "web",
// group = "group", bulk = "file".

import (
	"fmt"
	"io"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/importexport"
	"app/models"
	"app/services"
	"app/sms"
)

// UserRates is the per-segment price this user actually pays: their own
// tariff when set, otherwise the platform default.
func UserRates(r *web.Request, user *models.User) sms.Rates {
	rates := services.From(r).Rates
	if user.MaskingRatePaisa > 0 {
		rates.MaskingPaisa = user.MaskingRatePaisa
	}
	if user.NonMaskingRatePaisa > 0 {
		rates.NonMaskingPaisa = user.NonMaskingRatePaisa
	}
	return rates
}

// SendProps is the shared prop set every send form needs: approved sender
// IDs, the user's own rates, balance and saved templates (PHP template
// picker on each send page).
func SendProps(r *web.Request, user *models.User) (inertia.Props, error) {
	senders, err := model.Query[models.SenderID]().
		WhereEq("user_id", user.ID).
		WhereEq("status", "approved").
		OrderByDesc("is_default").OrderBy("name").OrderBy("id").
		Paginate(r, r.Page(50))
	if err != nil {
		return nil, err
	}
	templates, err := model.Query[models.Template]().
		WhereEq("user_id", user.ID).
		WhereEq("status", true).
		OrderBy("name").OrderBy("id").
		Paginate(r, r.PageNamed("templates", 50))
	if err != nil {
		return nil, err
	}
	return inertia.Props{
		"senders":       senders,
		"templates":     templates,
		"rates":         UserRates(r, user),
		"balance_paisa": user.BalancePaisa,
	}, nil
}

// OwnGroups lists the user's contact groups with member counts, for the
// group pickers on the Group SMS / Create Campaign / contacts pages.
func OwnGroups(r *web.Request, user *models.User) (any, error) {
	return model.Query[models.ContactGroup]().
		WhereEq("user_id", user.ID).
		WithCount("contacts").
		OrderBy("name").OrderBy("id").
		Paginate(r, r.PageNamed("groups", 100))
}

// ParseSchedule turns the PHP schedule_type/schedule pair into an optional
// dispatch time. schedule_type "schedule" requires a valid future-ish
// datetime; anything else means send now.
func ParseSchedule(scheduleType, value string) (*time.Time, error) {
	if scheduleType != "schedule" && value == "" {
		return nil, nil
	}
	if value == "" {
		return nil, fmt.Errorf("Enter the schedule date and time.")
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02 15:04"} {
		if t, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("Schedule time is not valid.")
}

// Dispatch resolves the sender, applies the user's own rates and the
// per-sender gateway selection, then sends via actions.SendSMS (mock
// gateway unless a live driver is fully configured server-side).
func Dispatch(r *web.Request, user *models.User, senderID *int64, recipients []string, body, source string, scheduledAt *time.Time) (actions.SendResult, error) {
	return DispatchNamed(r, user, senderID, recipients, body, source, scheduledAt, nil)
}

// DispatchNamed is Dispatch with a campaign name snapshot (Create
// Campaign); nil name for quick/group/bulk sends.
func DispatchNamed(r *web.Request, user *models.User, senderID *int64, recipients []string, body, source string, scheduledAt *time.Time, name *string) (actions.SendResult, error) {
	label, masking, sender, err := resolveSender(r, user, senderID)
	if err != nil {
		return actions.SendResult{}, &SenderError{err}
	}
	svc := services.From(r)
	sel := svc.ResolveForSenderPtr(r, sender)
	var senderRowID *int64
	if sender != nil {
		senderRowID = &sender.ID
	}
	return actions.SendSMS(r, svc.Gateway, UserRates(r, user), actions.SendInput{
		UserID:        user.ID,
		SenderID:      senderRowID,
		SenderLabel:   label,
		Masking:       masking,
		Recipients:    recipients,
		Body:          body,
		Source:        source,
		Name:          name,
		ScheduledAt:   scheduledAt,
		Gateway:       sel.Gateway,
		GatewayID:     sel.GatewayID,
		GatewayName:   sel.DisplayName(),
		GatewayDriver: sel.Driver,
	})
}

// SenderError marks a sender_id validation failure so callers can attach
// it to the sender field instead of the body/recipients fields.
type SenderError struct{ Err error }

func (e *SenderError) Error() string { return e.Err.Error() }

// DispatchError maps a Dispatch failure to the form field it belongs on.
func DispatchError(err error) *web.Response {
	if se, ok := err.(*SenderError); ok {
		return web.Invalid("sender_id", se.Err.Error())
	}
	return sendError(err)
}

// SentToast is the confirmation flash shared by the send pages.
func SentToast(r *web.Request, result actions.SendResult, scheduledAt *time.Time) {
	verb := "sent"
	if scheduledAt != nil && scheduledAt.After(time.Now()) {
		verb = "scheduled"
	}
	inertia.Flash(r, "toast", fmt.Sprintf(
		"%d SMS %s. Cost ৳%.2f, remaining balance ৳%.2f.",
		result.Quote.Recipients, verb,
		float64(result.Quote.CostPaisa)/100,
		float64(result.BalanceAfter)/100,
	))
}

// ApplyRange slices recipients by the PHP 1-based range_start/range_end
// fields (empty/0 end = all). Out-of-range values clamp instead of error.
func ApplyRange(numbers []string, start, end int64) []string {
	if start > 1 {
		if start > int64(len(numbers)) {
			return nil
		}
		numbers = numbers[start-1:]
	}
	if end > 0 {
		keep := end
		if start > 1 {
			keep = end - start + 1
		}
		if keep < 0 {
			return nil
		}
		if keep < int64(len(numbers)) {
			numbers = numbers[:keep]
		}
	}
	return numbers
}

// GroupNumbers returns the phone numbers of one own contact group, in
// contact order, optionally range-sliced. A group that is not the user's
// own is an error, never another customer's numbers.
func GroupNumbers(r *web.Request, user *models.User, groupID, rangeStart, rangeEnd int64) ([]string, *models.ContactGroup, error) {
	group, err := model.Query[models.ContactGroup]().
		WhereEq("id", groupID).WhereEq("user_id", user.ID).First(r)
	if err != nil {
		return nil, nil, fmt.Errorf("Selected group not found.")
	}
	contacts, err := model.Query[models.Contact]().
		WhereEq("user_id", user.ID).
		WhereRelationEq("groups", "id", group.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return nil, nil, err
	}
	numbers := make([]string, 0, len(contacts))
	for _, c := range contacts {
		numbers = append(numbers, c.Phone)
	}
	return ApplyRange(numbers, rangeStart, rangeEnd), &group, nil
}

// ExtractNumbers pulls valid mobile numbers out of uploaded CSV/TXT
// content: every comma/semicolon/whitespace separated token that
// normalizes to a Bangladeshi number is kept, headers and names are
// skipped, duplicates removed.
func ExtractNumbers(content string) []string {
	fields := strings.FieldsFunc(content, func(r rune) bool {
		switch r {
		case ',', ';', '\n', '\r', '\t', ' ', '"', '\'':
			return true
		}
		return false
	})
	seen := map[string]bool{}
	numbers := []string{}
	for _, field := range fields {
		number, err := sms.NormalizeNumber(field)
		if err != nil || seen[number] {
			continue
		}
		seen[number] = true
		numbers = append(numbers, number)
	}
	return numbers
}

// ---- Quick SMS (PHP users/quick-sms) ----

type QuickForm struct {
	SenderID   *int64 `json:"sender_id"`
	Recipients string `json:"recipients"`
	Body       string `json:"body"`
	// SmsType is the PHP Text/Unicode radio; encoding is still detected
	// from the body server-side, the radio is the user's declaration.
	SmsType      string `json:"sms_type"`
	ScheduleType string `json:"schedule_type"`
	ScheduledAt  string `json:"scheduled_at"`
}

func (f *QuickForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Recipients, rule.Required, rule.Max(20000)),
		rule.Field(&f.Body, rule.Required, rule.Max(5000)),
	)
}

func QuickCreate(r *web.Request) *web.Response {
	props, err := SendProps(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("QuickSms", props)
}

func QuickStore(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[QuickForm]()
	if err != nil {
		return web.Fail(err)
	}
	scheduledAt, err := ParseSchedule(form.ScheduleType, form.ScheduledAt)
	if err != nil {
		return web.Invalid("scheduled_at", err.Error())
	}
	result, err := Dispatch(r, user, form.SenderID, []string{form.Recipients}, form.Body, "web", scheduledAt)
	if err != nil {
		return DispatchError(err)
	}
	SentToast(r, result, scheduledAt)
	return web.Redirect("/messages")
}

// ---- Group SMS (PHP users/group-sms) ----

type GroupForm struct {
	SenderID     *int64 `json:"sender_id"`
	SmsType      string `json:"sms_type"`
	GroupID      int64  `json:"group_id"`
	RangeStart   int64  `json:"range_start"`
	RangeEnd     int64  `json:"range_end"`
	Body         string `json:"body"`
	ScheduleType string `json:"schedule_type"`
	ScheduledAt  string `json:"scheduled_at"`
}

func (f *GroupForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.GroupID, rule.Required),
		rule.Field(&f.Body, rule.Required, rule.Max(5000)),
	)
}

func GroupCreate(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	props, err := SendProps(r, user)
	if err != nil {
		return web.Fail(err)
	}
	groups, err := OwnGroups(r, user)
	if err != nil {
		return web.Fail(err)
	}
	props["groups"] = groups
	return inertia.Render("GroupSms", props)
}

func GroupStore(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[GroupForm]()
	if err != nil {
		return web.Fail(err)
	}
	scheduledAt, err := ParseSchedule(form.ScheduleType, form.ScheduledAt)
	if err != nil {
		return web.Invalid("scheduled_at", err.Error())
	}
	numbers, _, err := GroupNumbers(r, user, form.GroupID, form.RangeStart, form.RangeEnd)
	if err != nil {
		return web.Invalid("group_id", err.Error())
	}
	if len(numbers) == 0 {
		return web.Invalid("group_id", "This group has no contacts (or none within the range). Add contacts from the Contacts Book first.")
	}
	result, err := Dispatch(r, user, form.SenderID, numbers, form.Body, "group", scheduledAt)
	if err != nil {
		return DispatchError(err)
	}
	SentToast(r, result, scheduledAt)
	return web.Redirect("/campaigns")
}

// ---- Bulk SMS (PHP users/bulk-sms) ----

func BulkCreate(r *web.Request) *web.Response {
	props, err := SendProps(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("BulkSms", props)
}

type BulkForm struct {
	SenderID     *int64      `json:"sender_id"`
	Recipients   string      `json:"recipients"`
	Body         string      `json:"body"`
	SmsType      string      `json:"sms_type"`
	RangeStart   int64       `json:"range_start"`
	RangeEnd     int64       `json:"range_end"`
	ScheduleType string      `json:"schedule_type"`
	ScheduledAt  string      `json:"scheduled_at"`
	File         *web.Upload `json:"file"`
}

func (f *BulkForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(5000)),
		rule.Field(&f.Recipients, rule.Max(500000)),
	)
}

// BulkStore accepts a multipart form: a big recipients textarea and/or a
// CSV/TXT file upload whose numbers are read server-side, plus the PHP
// range and schedule fields.
func BulkStore(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[BulkForm]()
	if err != nil {
		return web.Fail(err)
	}
	scheduledAt, err := ParseSchedule(form.ScheduleType, form.ScheduledAt)
	if err != nil {
		return web.Invalid("scheduled_at", err.Error())
	}

	numbers := ExtractNumbers(form.Recipients)
	// Invalid typed numbers must surface, not silently drop: re-check the
	// textarea strictly when the user typed something.
	if typed := strings.TrimSpace(form.Recipients); typed != "" {
		if _, invalid := sms.ParseRecipients(typed); len(invalid) > 0 {
			return web.Invalid("recipients", "Some numbers are invalid: "+strings.Join(invalid, ", "))
		}
	}
	if form.File != nil && form.File.Size > 0 {
		if form.File.Size > 10<<20 {
			return web.Invalid("file", "Maximum file size is 10MB.")
		}
		file, oerr := form.File.Open()
		if oerr != nil {
			return web.Fail(oerr)
		}
		data, rerr := io.ReadAll(file)
		file.Close()
		if rerr != nil {
			return web.Fail(rerr)
		}
		// PHP accepts .csv/.ods/.xlsx/.xls; spreadsheets are flattened
		// to text first so their numbers extract like CSV numbers.
		text := string(data)
		if rows, serr := importexport.ReadSpreadsheetRows(data, form.File.Name); serr == nil && len(rows) > 0 {
			text = importexport.SpreadsheetText(rows)
		}
		seen := map[string]bool{}
		for _, n := range numbers {
			seen[n] = true
		}
		for _, n := range ExtractNumbers(text) {
			if !seen[n] {
				seen[n] = true
				numbers = append(numbers, n)
			}
		}
	}
	numbers = ApplyRange(numbers, form.RangeStart, form.RangeEnd)
	if len(numbers) == 0 {
		return web.Invalid("recipients", "Enter at least one valid number — type it in the textarea or upload a CSV/ODS/XLSX/XLS file.")
	}

	result, err := Dispatch(r, user, form.SenderID, numbers, form.Body, "file", scheduledAt)
	if err != nil {
		return DispatchError(err)
	}
	SentToast(r, result, scheduledAt)
	return web.Redirect("/campaigns")
}
