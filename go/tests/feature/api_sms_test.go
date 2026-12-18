package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAPISendWithValidKeyUsesMockGateway(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })

	plain, key, err := models.NewAPIKey(user.ID, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &key); err != nil {
		t.Fatal(err)
	}

	client.WithHeader("X-API-Key", plain).
		PostJSON("/api/sms/send", map[string]any{
			"to":      "01712345678",
			"message": "Hello from API",
		}).
		AssertCreated().
		AssertJSON(map[string]any{
			"recipients":    1,
			"segments":      1,
			"cost_paisa":    35,
			"balance_paisa": 9965,
			"status":        "completed",
		})

	client.AssertDatabaseCount("messages", 1)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 9965})
}

func TestAPIRejectsMissingAndWrongKeys(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })

	_, key, err := models.NewAPIKey(user.ID, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &key); err != nil {
		t.Fatal(err)
	}

	client.PostJSON("/api/sms/send", map[string]any{
		"to": "01712345678", "message": "hi",
	}).AssertUnauthorized()

	client.WithHeader("X-API-Key", "sc_wrong-key").
		PostJSON("/api/sms/send", map[string]any{
			"to": "01712345678", "message": "hi",
		}).AssertUnauthorized()

	client.WithHeader("X-API-Key", "sc_wrong-key").
		GetJSON("/api/sms/balance").
		AssertUnauthorized()

	client.AssertDatabaseCount("messages", 0)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 10000})
}

func TestDLRWebhookUpdatesMessageStatusOnly(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.BalancePaisa = 10000 })

	plain, key, err := models.NewAPIKey(user.ID, "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &key); err != nil {
		t.Fatal(err)
	}

	client.WithHeader("X-API-Key", plain).
		PostJSON("/api/sms/send", map[string]any{
			"to": "01712345678", "message": "Hello",
		}).AssertCreated()

	message, err := model.Query[models.Message]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if message.ProviderID == nil {
		t.Fatal("mock send should record a provider id")
	}

	// No secret, no update.
	client.PostJSON("/api/dlr", map[string]any{
		"provider_id": *message.ProviderID, "status": "delivered",
	}).AssertUnauthorized()

	client.WithHeader("X-DLR-Secret", "test-dlr-secret").
		PostJSON("/api/dlr", map[string]any{
			"provider_id": *message.ProviderID, "status": "delivered",
		}).
		AssertOK().
		AssertJSON(map[string]any{"status": "delivered"})

	client.AssertDatabaseHas("messages", db.Values{
		"id": message.ID, "status": "delivered", "dlr_status": "delivered",
	})
	// DLR never moves money.
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "balance_paisa": 9965})
}
