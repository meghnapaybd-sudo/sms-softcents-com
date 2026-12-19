package sendsms

import (
	"errors"
	"fmt"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/sms"
)

type SendForm struct {
	SenderID    *int64 `json:"sender_id"`
	Recipients  string `json:"recipients"`
	Body        string `json:"body"`
	Queued      bool   `json:"queued"`
	ScheduledAt string `json:"scheduled_at"` // RFC3339 / datetime-local, optional
}

func (f *SendForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Recipients, rule.Required, rule.Max(20000)),
		rule.Field(&f.Body, rule.Required, rule.Max(5000)),
	)
}

func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	senders, err := model.Query[models.SenderID]().
		WhereEq("user_id", user.ID).
		WhereEq("status", "approved").
		OrderBy("name").OrderBy("id").
		Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("SendSms", inertia.Props{
		"senders":       senders,
		"rates":         services.From(r).Rates,
		"balance_paisa": user.BalancePaisa,
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form, err := r.Validate[SendForm]()
	if err != nil {
		return web.Fail(err)
	}

	label, masking, sender, err := resolveSender(r, user, form.SenderID)
	if err != nil {
		return web.Invalid("sender_id", err.Error())
	}

	svc := services.From(r)
	rates := svc.Rates
	if user.MaskingRatePaisa > 0 {
		rates.MaskingPaisa = user.MaskingRatePaisa
	}
	if user.NonMaskingRatePaisa > 0 {
		rates.NonMaskingPaisa = user.NonMaskingRatePaisa
	}
	// Per-sender gateway selection: sender.gateway_id picks the driver
	// (mock/live fail-closed rules inside the resolver).
	var scheduledAt *time.Time
	if form.ScheduledAt != "" {
		for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04:05"} {
			if t, perr := time.ParseInLocation(layout, form.ScheduledAt, time.Local); perr == nil {
				scheduledAt = &t
				break
			}
		}
		if scheduledAt == nil {
			return web.Invalid("scheduled_at", "Schedule time is not valid.")
		}
	}
	sel := svc.ResolveForSenderPtr(r, sender)
	var senderRowID *int64
	if sender != nil {
		senderRowID = &sender.ID
	}
	result, err := actions.SendSMS(r, svc.Gateway, rates, actions.SendInput{
		UserID:        user.ID,
		SenderID:      senderRowID,
		SenderLabel:   label,
		Masking:       masking,
		Recipients:    []string{form.Recipients},
		Body:          form.Body,
		Source:        "web",
		Queued:        form.Queued,
		ScheduledAt:   scheduledAt,
		Gateway:       sel.Gateway,
		GatewayID:     sel.GatewayID,
		GatewayName:   sel.DisplayName(),
		GatewayDriver: sel.Driver,
	})
	if err != nil {
		return sendError(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf(
		"%d SMS sent. Cost ৳%.2f, remaining balance ৳%.2f.",
		result.Quote.Recipients,
		float64(result.Quote.CostPaisa)/100,
		float64(result.BalanceAfter)/100,
	))
	return web.RedirectRoute("reports.index")
}

// resolveSender turns an optional sender_id into the label and masking flag a
// send charges at. No sender selected defaults to the user's first approved
// Sender ID (PHP required senderid_id; the compat API defaults the same
// way). Sending with the literal label "Non-Masking" is rejected by live
// providers ("Invalid Sender ID"), so it is only allowed in mock mode.
func resolveSender(r *web.Request, user *models.User, senderID *int64) (string, bool, *models.SenderID, error) {
	if senderID == nil {
		sender, err := model.Query[models.SenderID]().
			WhereEq("user_id", user.ID).
			WhereEq("status", "approved").
			OrderByDesc("is_default").OrderBy("id").
			First(r)
		if err == nil {
			return sender.Name, sender.Masking, &sender, nil
		}
		if services.From(r).IsMock() {
			return "Non-Masking", false, nil, nil
		}
		return "", false, nil, errors.New("No approved Sender ID on this account. Please contact support to get a Sender ID approved before sending SMS.")
	}
	sender, err := model.Query[models.SenderID]().
		WhereEq("id", *senderID).
		WhereEq("user_id", user.ID).
		WhereEq("status", "approved").
		First(r)
	if err != nil {
		return "", false, nil, errors.New("The selected Sender ID is not approved.")
	}
	return sender.Name, sender.Masking, &sender, nil
}

func sendError(err error) *web.Response {
	switch {
	case errors.Is(err, sms.ErrInsufficientBalance):
		return web.Invalid("body", "Insufficient balance. Please buy a package and try again.")
	case errors.Is(err, sms.ErrInvalidNumber):
		return web.Invalid("recipients", "Some numbers are invalid: "+err.Error())
	case errors.Is(err, actions.ErrNoRecipients):
		return web.Invalid("recipients", "Enter at least one valid number.")
	default:
		// Provider/gateway rejection: show it on the form instead of a
		// bare 500 so the user knows the SMS did not go out (balance is
		// not charged on gateway failure).
		return web.Invalid("body", "SMS could not be sent: "+err.Error())
	}
}
