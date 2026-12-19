// Package api serves the HTTP SMS API: API-key authenticated sends and the
// provider DLR webhook. Sends go through the same action (and mock gateway)
// as the web form.
package api

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/date"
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
	To         string   `json:"to"`
	Recipients []string `json:"recipients"`
	Message    string   `json:"message"`
	Body       string   `json:"body"`
	SenderID   string   `json:"sender_id"`
	Masking    bool     `json:"masking"`
}

func (f *SendForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.To, rule.Max(20000)),
		rule.Field(&f.Message, rule.Max(5000)),
		rule.Field(&f.Body, rule.Max(5000)),
		rule.Field(&f.SenderID, rule.Max(11)),
	)
}

func Send(r *web.Request) *web.Response {
	user, err := authenticate(r)
	if err != nil {
		return unauthorized()
	}

	form, err := r.Validate[SendForm]()
	if err != nil {
		return web.Fail(err)
	}

	body := form.Message
	if body == "" {
		body = form.Body
	}
	if strings.TrimSpace(body) == "" {
		return web.JSON(map[string]string{"error": "message is required"}).WithStatus(http.StatusUnprocessableEntity)
	}

	recipients := form.Recipients
	if form.To != "" {
		recipients = append(recipients, form.To)
	}

	label, masking, senderRowID, sender, err := resolveSender(r, user, form.SenderID, form.Masking)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}

	svc := services.From(r)
	sel := svc.ResolveForSenderPtr(r, sender)
	result, err := actions.SendSMS(r, svc.Gateway, svc.Rates, actions.SendInput{
		UserID:        user.ID,
		SenderID:      senderRowID,
		SenderLabel:   label,
		Masking:       masking,
		Recipients:    recipients,
		Body:          body,
		Source:        "api",
		Gateway:       sel.Gateway,
		GatewayID:     sel.GatewayID,
		GatewayName:   sel.DisplayName(),
		GatewayDriver: sel.Driver,
	})
	if err != nil {
		switch {
		case errors.Is(err, sms.ErrInsufficientBalance):
			return web.JSON(map[string]string{"error": "insufficient balance"}).WithStatus(http.StatusPaymentRequired)
		case errors.Is(err, sms.ErrInvalidNumber), errors.Is(err, actions.ErrNoRecipients):
			return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
		default:
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]any{
		"campaign_id":    result.Campaign.ID,
		"recipients":     result.Quote.Recipients,
		"segments":       result.Quote.Analysis.Segments,
		"encoding":       result.Quote.Analysis.Encoding,
		"cost_paisa":     result.Quote.CostPaisa,
		"balance_paisa":  result.BalanceAfter,
		"status":         result.Campaign.Status,
		"gateway":        result.GatewayName,
		"gateway_driver": result.GatewayDriver,
	}).WithStatus(http.StatusCreated)
}

func Balance(r *web.Request) *web.Response {
	user, err := authenticate(r)
	if err != nil {
		return unauthorized()
	}
	return web.JSON(map[string]any{
		"balance_paisa": user.BalancePaisa,
		"balance_taka":  float64(user.BalancePaisa) / 100,
	})
}

type DLRForm struct {
	ProviderID string `json:"provider_id"`
	MessageID  string `json:"message_id"`
	Status     string `json:"status"`
}

func (f *DLRForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.Max(50)),
	)
}

// DLR receives a delivery report and updates the message status only. It
// requires the shared secret; with none configured it rejects everything.
func DLR(r *web.Request) *web.Response {
	secret := services.From(r).DLRSecret
	presented := r.Header.Get("X-DLR-Secret")
	if secret == "" || subtle.ConstantTimeCompare([]byte(presented), []byte(secret)) != 1 {
		return unauthorized()
	}

	form, err := r.Validate[DLRForm]()
	if err != nil {
		return web.Fail(err)
	}
	providerID := form.ProviderID
	if providerID == "" {
		providerID = form.MessageID
	}
	if providerID == "" {
		return web.JSON(map[string]string{"error": "provider_id is required"}).WithStatus(http.StatusUnprocessableEntity)
	}

	message, err := actions.ApplyDLR(r, providerID, form.Status)
	if err != nil {
		return web.JSON(map[string]string{"error": "message not found"}).WithStatus(http.StatusNotFound)
	}

	return web.JSON(map[string]any{
		"message_id":  message.ID,
		"provider_id": providerID,
		"status":      message.Status,
	})
}

// authenticate resolves the API key from X-API-Key or a Bearer token. Only
// the key's hash is stored, so lookup is by hash and revoked keys fail.
func authenticate(r *web.Request) (*models.User, error) {
	plain := r.Header.Get("X-API-Key")
	if plain == "" {
		plain = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	}
	if plain == "" {
		return nil, errors.New("missing api key")
	}

	key, err := apiKeyLookup(r, plain)
	if err != nil {
		return nil, err
	}

	user, err := model.Find[models.User](r, key.UserID)
	if err != nil {
		return nil, err
	}

	now := date.Now(r)
	key.LastUsedAt = &now
	_ = model.Save(r, &key)

	return &user, nil
}

func resolveSender(r *web.Request, user *models.User, label string, masking bool) (string, bool, *int64, *models.SenderID, error) {
	if label == "" {
		if masking {
			return "", false, nil, nil, errors.New("masking send requires an approved sender_id")
		}
		// Default to the user's first approved Sender ID (PHP compat
		// behaviour); live providers reject the literal "Non-Masking".
		sender, err := model.Query[models.SenderID]().
			WhereEq("user_id", user.ID).
			WhereEq("status", "approved").
			OrderByDesc("is_default").OrderBy("id").
			First(r)
		if err == nil {
			return sender.Name, sender.Masking, &sender.ID, &sender, nil
		}
		if services.From(r).IsMock() {
			return "Non-Masking", false, nil, nil, nil
		}
		return "", false, nil, nil, errors.New("no approved sender_id on this account")
	}

	sender, err := model.Query[models.SenderID]().
		WhereEq("user_id", user.ID).
		WhereEq("name", label).
		WhereEq("status", "approved").
		First(r)
	if err != nil {
		return "", false, nil, nil, errors.New("sender_id is not approved for this account")
	}
	return sender.Name, sender.Masking, &sender.ID, &sender, nil
}

func unauthorized() *web.Response {
	return web.JSON(map[string]string{"error": "unauthorized"}).WithStatus(http.StatusUnauthorized)
}
