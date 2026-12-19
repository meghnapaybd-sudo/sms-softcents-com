package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Migrated Sanctum tokens ("id|token", hash of the part after the pipe)
// and the PHP secret-only balance fallback must keep working after the
// Go cutover; CP provisioning depends on both.
func TestLegacySanctumTokenAndSecretFallback(t *testing.T) {
	client := tests.New(t)
	operator := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSuperAdmin
		u.Status = "pending"
	})
	tokenPart := "legacy-sanctum-token-part-for-test"
	key := models.APIKey{UserID: operator.ID, Name: "pnlcs_billing_provisioning",
		KeyHash: models.HashAPIKey(tokenPart)}
	if err := model.Create(client.Context(), &key); err != nil {
		t.Fatal(err)
	}
	client.WithHeader("Authorization", "Bearer 3|"+tokenPart).
		Get("/api/whmcs/ping").AssertOK()

	secret := "legacy-client-secret-for-test"
	cid := "ABC123"
	secretHash := models.HashAPIKey(secret)
	client.Create(factories.User, func(u *models.User) {
		u.ClientID = &cid
		u.ClientSecretHash = &secretHash
		u.AllowAPI = true
		u.BalancePaisa = 12345
	})
	// Wrong client_id still resolves by secret alone, as PHP did.
	client.Get("/check-balance?clientId=99&clientSecret=" + secret).AssertOK()
	client.Get("/check-balance?clientId=99&clientSecret=wrong").AssertUnauthorized()
}
