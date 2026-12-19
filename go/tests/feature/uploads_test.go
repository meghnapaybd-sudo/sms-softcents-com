package feature_test

import (
	"bytes"
	"encoding/binary"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Avatar/logo/favicon uploads land on the faked public disk under
// uploads/<dir>/ with a random name; the DB stores that relative path.

func reloadUser(t *testing.T, client *laraveltest.Client, id int64) models.User {
	t.Helper()
	user, err := model.Query[models.User]().WhereEq("id", id).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func assertStoredPath(t *testing.T, path *string, prefix, suffix string) string {
	t.Helper()
	if path == nil || !strings.HasPrefix(*path, prefix) || !strings.HasSuffix(*path, suffix) ||
		strings.Contains(*path, "..") {
		t.Fatalf("stored path wrong: %v (want %s*%s)", path, prefix, suffix)
	}
	return *path
}

// minimalICO wraps a PNG in an ICO container (Vista-style), like a real
// favicon.ico upload.
func minimalICO(png []byte) []byte {
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, []uint16{0, 1, 1}) // reserved, type=icon, count
	buf.Write([]byte{1, 1, 0, 0})                                  // 1x1, no palette
	_ = binary.Write(&buf, binary.LittleEndian, []uint16{1, 32})   // planes, bit count
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(png)))  // image size
	_ = binary.Write(&buf, binary.LittleEndian, uint32(6+16))      // image offset
	buf.Write(png)
	return buf.Bytes()
}

func TestProfileAvatarUploadReplaceAndValidation(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)
	fields := url.Values{
		"_method": {"PUT"}, "name": {user.Name}, "email": {user.Email},
	}

	// Traversal-y client filename is ignored; a random name is stored.
	client.ActingAs(&user).From("/profile").
		Upload("/profile", fields, webtest.FakeImage("image", "../../evil.png", 10, 10)).
		AssertRedirectBackWithoutErrors()
	first := assertStoredPath(t, reloadUser(t, client, user.ID).Image, "uploads/avatars/", ".png")
	if strings.Contains(first, "evil") {
		t.Fatalf("client filename leaked into stored path: %s", first)
	}
	client.Disk("public").AssertExists(first)
	// Public disk serves the file at /storage/<path>.
	client.Get("/storage/" + first).AssertOK()

	// Replacing the avatar deletes the old file.
	client.ActingAs(&user).From("/profile").
		Upload("/profile", fields, webtest.FakeImage("image", "new.png", 12, 12)).
		AssertRedirectBackWithoutErrors()
	second := assertStoredPath(t, reloadUser(t, client, user.ID).Image, "uploads/avatars/", ".png")
	if second == first {
		t.Fatalf("avatar path did not change on replace: %s", second)
	}
	client.Disk("public").AssertExists(second).AssertMissing(first)

	// A renamed non-image is rejected and the avatar is unchanged.
	client.ActingAs(&user).From("/profile").
		Upload("/profile", fields, webtest.FakeFile("image", "fake.png", 10)).
		AssertRedirectBackWithErrors("image")
	if got := reloadUser(t, client, user.ID).Image; got == nil || *got != second {
		t.Fatalf("invalid upload changed avatar: %v", got)
	}

	// An image over 2MB is rejected.
	big := append(webtest.FakeImage("image", "big.png", 10, 10).Content,
		make([]byte, 2<<20)...)
	client.ActingAs(&user).From("/profile").
		Upload("/profile", fields, webtest.File{Field: "image", Name: "big.png", Content: big}).
		AssertRedirectBackWithErrors("image")
	if got := reloadUser(t, client, user.ID).Image; got == nil || *got != second {
		t.Fatalf("oversize upload changed avatar: %v", got)
	}

	// Profile update without a file keeps the avatar.
	client.ActingAs(&user).From("/profile").
		Put("/profile", url.Values{"name": {"New Name"}, "email": {user.Email}}).
		AssertRedirectBackWithoutErrors()
	kept := reloadUser(t, client, user.ID)
	if kept.Name != "New Name" || kept.Image == nil || *kept.Image != second {
		t.Fatalf("no-file update lost avatar: %+v", kept)
	}
}

func TestAdminGeneralSettingsLogoFaviconUpload(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleAdmin })
	customer := client.Create(factories.User)

	// Customers cannot upload site branding.
	client.ActingAs(&customer).From("/dashboard").
		Upload("/admin/settings/general", url.Values{"title": {"Hacked"}},
			webtest.FakeImage("logo_file", "logo.png", 10, 10)).
		AssertForbidden()

	png := webtest.FakeImage("x", "x.png", 16, 16).Content
	client.ActingAs(&admin).From("/admin/settings").
		Upload("/admin/settings/general", url.Values{"title": {"SoftCents SMS"}},
			webtest.FakeImage("logo_file", "logo.png", 100, 40),
			webtest.File{Field: "favicon_file", Name: "favicon.ico", Content: minimalICO(png)},
			webtest.FakeImage("front_logo_file", "front.png", 100, 40),
		).AssertRedirectBackWithoutErrors()

	general, err := models.GetOptionMap(client.Context(), models.OptionGeneral)
	if err != nil {
		t.Fatal(err)
	}
	logo, _ := general["logo"].(string)
	favicon, _ := general["favicon"].(string)
	frontLogo, _ := general["front_logo"].(string)
	assertStoredPath(t, &logo, "uploads/settings/", ".png")
	assertStoredPath(t, &favicon, "uploads/settings/", ".ico")
	assertStoredPath(t, &frontLogo, "uploads/settings/", ".png")
	client.Disk("public").AssertExists(logo).AssertExists(favicon).AssertExists(frontLogo)

	// Replacing only the logo keeps favicon/front-logo and deletes the
	// old logo file.
	client.ActingAs(&admin).From("/admin/settings").
		Upload("/admin/settings/general", url.Values{"title": {"SoftCents SMS"}},
			webtest.FakeImage("logo_file", "logo2.png", 100, 40)).
		AssertRedirectBackWithoutErrors()
	general, _ = models.GetOptionMap(client.Context(), models.OptionGeneral)
	newLogo, _ := general["logo"].(string)
	if newLogo == logo || general["favicon"] != favicon || general["front_logo"] != frontLogo {
		t.Fatalf("logo replace wrong: %v", general)
	}
	client.Disk("public").AssertExists(newLogo).AssertMissing(logo)

	// Invalid image is rejected and nothing changes.
	client.ActingAs(&admin).From("/admin/settings").
		Upload("/admin/settings/general", url.Values{"title": {"SoftCents SMS"}},
			webtest.FakeFile("logo_file", "logo.png", 10)).
		AssertRedirectBackWithErrors("logo_file")
	general, _ = models.GetOptionMap(client.Context(), models.OptionGeneral)
	if general["logo"] != newLogo {
		t.Fatalf("invalid upload changed logo: %v", general)
	}
}

func TestWhiteLabelLogoFaviconUpload(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	sp := client.Create(factories.User, func(u *models.User) { u.Role = models.RoleSP })
	customer := client.Create(factories.User)

	// Plain customers have no white-label panel.
	client.ActingAs(&customer).From("/dashboard").
		Upload("/reseller/white-label", url.Values{"white_label_title": {"Nope"}},
			webtest.FakeImage("white_label_logo_file", "logo.png", 10, 10)).
		AssertForbidden()

	client.ActingAs(&sp).From("/reseller/white-label").
		Upload("/reseller/white-label", url.Values{"white_label_title": {"My Brand"}},
			webtest.FakeImage("white_label_logo_file", "logo.png", 100, 40),
			webtest.FakeImage("white_label_favicon_file", "favicon.png", 16, 16),
		).AssertRedirectBackWithoutErrors()
	saved := reloadUser(t, client, sp.ID)
	logo := assertStoredPath(t, saved.WhiteLabelLogo, "uploads/white-label/", ".png")
	favicon := assertStoredPath(t, saved.WhiteLabelFavicon, "uploads/white-label/", ".png")
	client.Disk("public").AssertExists(logo).AssertExists(favicon)

	// Saving the form again without files keeps logo and favicon.
	client.ActingAs(&sp).From("/reseller/white-label").
		Post("/reseller/white-label", url.Values{"white_label_title": {"My Brand 2"}}).
		AssertRedirectBackWithoutErrors()
	kept := reloadUser(t, client, sp.ID)
	if kept.WhiteLabelLogo == nil || *kept.WhiteLabelLogo != logo ||
		kept.WhiteLabelFavicon == nil || *kept.WhiteLabelFavicon != favicon {
		t.Fatalf("no-file save lost white-label images: %+v", kept)
	}

	// Replacing the favicon deletes the old file, logo untouched.
	client.ActingAs(&sp).From("/reseller/white-label").
		Upload("/reseller/white-label", url.Values{"white_label_title": {"My Brand 2"}},
			webtest.FakeImage("white_label_favicon_file", "favicon2.png", 16, 16)).
		AssertRedirectBackWithoutErrors()
	replaced := reloadUser(t, client, sp.ID)
	newFavicon := assertStoredPath(t, replaced.WhiteLabelFavicon, "uploads/white-label/", ".png")
	if newFavicon == favicon || replaced.WhiteLabelLogo == nil || *replaced.WhiteLabelLogo != logo {
		t.Fatalf("favicon replace wrong: %+v", replaced)
	}
	client.Disk("public").AssertExists(newFavicon).AssertMissing(favicon).AssertExists(logo)

	// Invalid image is rejected and nothing changes.
	client.ActingAs(&sp).From("/reseller/white-label").
		Upload("/reseller/white-label", url.Values{"white_label_title": {"My Brand 2"}},
			webtest.FakeFile("white_label_logo_file", "logo.png", 10)).
		AssertRedirectBackWithErrors("white_label_logo_file")
	if got := reloadUser(t, client, sp.ID).WhiteLabelLogo; got == nil || *got != logo {
		t.Fatalf("invalid upload changed white-label logo: %v", got)
	}
}
