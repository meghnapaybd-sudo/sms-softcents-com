package apikeys

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type KeyForm struct {
	Name string `json:"name"`
}

func (f *KeyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	keys, err := model.Query[models.APIKey]().
		WhereEq("user_id", user.ID).
		Latest().Latest("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	clientID := ""
	if user.ClientID != nil {
		clientID = *user.ClientID
	}
	return inertia.Render("ApiKeys", inertia.Props{
		"keys": keys, "client_id": clientID,
		"allow_api": user.AllowAPI, "has_secret": user.ClientSecretHash != nil,
	})
}

// Store creates a key and flashes the plain value once; only its hash is kept.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form, err := r.Validate[KeyForm]()
	if err != nil {
		return web.Fail(err)
	}

	plain, key, err := models.NewAPIKey(user.ID, form.Name)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &key); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "api_key", plain)
	inertia.Flash(r, "toast", "API key created — copy it now, it will not be shown again.")
	return web.Back()
}

// Destroy revokes a key instead of deleting its history.
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	key, err := model.Query[models.APIKey]().
		WhereEq("id", r.PathValue("key")).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	key.RevokedAt = &now
	if err := model.Save(r, &key); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "API key has been revoked.")
	return web.Back()
}
