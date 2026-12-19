package apikeys

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// DeveloperOptions is the PHP user developer-options page: client_id,
// API access flag, and client_secret regeneration (shown once, hash kept).
func DeveloperOptions(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	clientID := ""
	if user.ClientID != nil {
		clientID = *user.ClientID
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "client_id": clientID, "allow_api": user.AllowAPI,
			"has_secret": user.ClientSecretHash != nil,
		})
	}
	return inertia.Render("DeveloperOptions", inertia.Props{
		"client_id": clientID, "allow_api": user.AllowAPI,
		"has_secret": user.ClientSecretHash != nil,
	})
}

// RegenerateSecret rotates client_id (if missing) + client_secret.
func RegenerateSecret(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return web.Fail(err)
	}
	plain := "scs_" + hex.EncodeToString(raw)
	hash := models.HashAPIKey(plain)
	user.ClientSecretHash = &hash
	if user.ClientID == nil || *user.ClientID == "" {
		cid := fmt.Sprintf("client-%d", user.ID)
		user.ClientID = &cid
	}
	user.AllowAPI = true
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "client_secret", plain)
	inertia.Flash(r, "toast", "Client secret created — copy it now, it will not be shown again.")
	return web.Back()
}
