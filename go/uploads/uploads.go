// Package uploads stores user-uploaded images (profile avatar, site
// logo/favicon, reseller white-label logo/favicon) on the framework
// "public" disk, i.e. storage/app/public/uploads/<dir>/ on disk, served
// by the framework at /storage/uploads/<dir>/<file>. Callers validate the
// upload first (rule.Image / rule.Mimes + rule.Max in their form Rules);
// this package only owns where files land and how replaced files are
// cleaned up. The client-supplied filename is never used as a path:
// Store generates a random name with an extension detected from the
// file contents, so path traversal and overwrite-by-name are impossible.
package uploads

import (
	"context"
	"path"
	"strings"

	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// Size limits in kilobytes, for use as rule.Max(...) in form rules.
const (
	MaxImageKB   = 2048 // avatar / logo
	MaxFaviconKB = 1024
)

// StoreImage saves a validated image upload under uploads/<dir>/ on the
// public disk and returns the disk-relative path to persist in the DB
// (e.g. "uploads/avatars/<random>.png"; public URL is "/storage/"+path).
// dir is a fixed server-side label ("avatars", "settings",
// "white-label"), never user input.
func StoreImage(ctx context.Context, upload *web.Upload, dir string) (string, error) {
	return upload.Store(ctx, storage.Use("public"), "uploads/"+dir)
}

// DeleteImage best-effort removes a previously stored upload after it has
// been replaced. Only paths this app could have written are touched:
// disk-relative, under uploads/, no traversal, no absolute/URL paths.
// Imported PHP paths outside uploads/ (or full URLs) are left alone, and
// a missing file is not an error.
func DeleteImage(ctx context.Context, storedPath string) {
	clean := path.Clean(strings.TrimSpace(storedPath))
	if clean == "." || !strings.HasPrefix(clean, "uploads/") ||
		strings.Contains(clean, "..") || strings.Contains(clean, "://") {
		return
	}
	_ = storage.Use("public").Delete(ctx, clean)
}
