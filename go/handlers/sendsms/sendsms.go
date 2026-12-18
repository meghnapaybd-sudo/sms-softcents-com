package sendsms

import (
	"errors"
	"fmt"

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
	SenderID   *int64 `json:"sender_id"`
	Recipients string `json:"recipients"`
	Body       string `json:"body"`
	Queued     bool   `json:"queued"`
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

	label, masking, err := resolveSender(r, user, form.SenderID)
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
	result, err := actions.SendSMS(r, svc.Gateway, rates, actions.SendInput{
		UserID:      user.ID,
		SenderID:    form.SenderID,
		SenderLabel: label,
		Masking:     masking,
		Recipients:  []string{form.Recipients},
		Body:        form.Body,
		Source:      "web",
		Queued:      form.Queued,
	})
	if err != nil {
		return sendError(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf(
		"%dটি SMS পাঠানো হয়েছে (mock)। খরচ ৳%.2f, বাকি ব্যালেন্স ৳%.2f।",
		result.Quote.Recipients,
		float64(result.Quote.CostPaisa)/100,
		float64(result.BalanceAfter)/100,
	))
	return web.RedirectRoute("reports.index")
}

// resolveSender turns an optional sender_id into the label and masking flag a
// send charges at. No sender means a non-masking send.
func resolveSender(r *web.Request, user *models.User, senderID *int64) (string, bool, error) {
	if senderID == nil {
		return "Non-Masking", false, nil
	}
	sender, err := model.Query[models.SenderID]().
		WhereEq("id", *senderID).
		WhereEq("user_id", user.ID).
		WhereEq("status", "approved").
		First(r)
	if err != nil {
		return "", false, errors.New("নির্বাচিত Sender ID অনুমোদিত নয়।")
	}
	return sender.Name, sender.Masking, nil
}

func sendError(err error) *web.Response {
	switch {
	case errors.Is(err, sms.ErrInsufficientBalance):
		return web.Invalid("body", "ব্যালেন্স যথেষ্ট নয়। প্যাকেজ কিনে আবার চেষ্টা করুন।")
	case errors.Is(err, sms.ErrInvalidNumber):
		return web.Invalid("recipients", "কিছু নম্বর সঠিক নয়: "+err.Error())
	case errors.Is(err, actions.ErrNoRecipients):
		return web.Invalid("recipients", "অন্তত একটি সঠিক নম্বর দিন।")
	default:
		return web.Fail(err)
	}
}
