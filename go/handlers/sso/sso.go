// Package sso implements the signed 1-click admin SSO link from
// cb.softcents.com, mirroring the live PHP `GET /cb-admin-sso` closure:
//
//	GET /cb-admin-sso?email=&target=&ts=&sig=
//	sig = HMAC-SHA256("sms|{email}|{target}|{ts}", shared secret)
//
// Rules (identical to PHP): 90-second window, target must start with
// /admin/ (and not //), the email must belong to an admin/superadmin —
// with a fallback to the first superadmin (then admin) for
// @softcents.com emails that have no local account. No configured secret
// means the endpoint fails closed for everyone.
package sso

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// WindowSeconds is the accepted clock skew / link lifetime.
const WindowSeconds = 90

type query struct {
	Email  string `json:"email"`
	Target string `json:"target"`
	TS     int64  `json:"ts"`
	Sig    string `json:"sig"`
}

// Sign computes the SSO signature for a link. Exported so the CB side's
// link format has exactly one definition and tests sign the same way.
func Sign(secret, email, target string, ts int64) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("sms|" + email + "|" + target + "|" + strconv.FormatInt(ts, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

// AdminSSO verifies the signed link and logs the matching admin in,
// redirecting to target. It is a guest route: a valid signature is the
// credential, so it must not sit behind session auth.
func AdminSSO(r *web.Request) *web.Response {
	params, err := r.Query[query]()
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	secret := strings.TrimSpace(services.From(r).CBSSOToken)
	email := strings.ToLower(strings.TrimSpace(params.Email))
	target := strings.TrimSpace(params.Target)
	if target == "" {
		target = "/admin/users"
	}
	sig := strings.TrimSpace(params.Sig)

	// Fail closed: no secret configured, missing fields, or a stale link
	// are all the same 403 (PHP aborts 403 for each).
	if secret == "" || email == "" || sig == "" ||
		abs(time.Now().Unix()-params.TS) > WindowSeconds {
		return web.Abort(http.StatusForbidden)
	}
	if !strings.HasPrefix(target, "/admin/") || strings.HasPrefix(target, "//") {
		return web.Abort(http.StatusBadRequest)
	}
	if !hmac.Equal([]byte(Sign(secret, email, target, params.TS)), []byte(sig)) {
		return web.Abort(http.StatusForbidden)
	}

	admin, err := findAdmin(r, email)
	if err != nil {
		return web.Abort(http.StatusForbidden)
	}
	// PHP logs in with remember=true and regenerates the session; the
	// framework's Login rotates the session ID on privilege change.
	if err := auth.Login(r, &admin, true); err != nil {
		return web.Fail(err)
	}
	return web.Redirect(target)
}

func findAdmin(r *web.Request, email string) (models.User, error) {
	admins, err := model.Query[models.User]().
		WhereIn("role", []models.Role{models.RoleAdmin, models.RoleSuperAdmin}).
		OrderBy("id").
		Get(r)
	if err != nil {
		return models.User{}, err
	}
	for _, admin := range admins {
		if strings.EqualFold(admin.Email, email) {
			return admin, nil
		}
	}
	// Fallback (PHP): a @softcents.com staff email without a local
	// account logs in as the first superadmin, else the first admin.
	if strings.HasSuffix(email, "@softcents.com") {
		for _, admin := range admins {
			if admin.Role == models.RoleSuperAdmin {
				return admin, nil
			}
		}
		if len(admins) > 0 {
			return admins[0], nil
		}
	}
	return models.User{}, errors.New("sso: admin account not found")
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
