package commands

// Rehearsal import for the live PHP `options` table:
//
//	app settings:import <export.json> [--dry-run]
//
// Export from a live COPY (never point this at live, and never commit the
// export): SELECT json_agg(row_to_json(o)) FROM options o;  — or a plain
// {"general": {...}, "notice": {...}} object. Rows upsert by key into the
// Go options table; secret-looking keys/fields are skipped/dropped and only
// key/field names + counts are printed, never values.

import (
	"context"
	"fmt"
	"os"
	"strings"

	"go.laravel.com/console"

	"app/models"
)

type SettingsImport struct{}

func (*SettingsImport) Name() string { return "settings:import" }
func (*SettingsImport) Description() string {
	return "Import options/settings from a live-copy JSON export (secret fields dropped)"
}

func (*SettingsImport) Run(ctx context.Context, c *console.Console) error {
	// The console framework rejects undeclared positional args, so the
	// file/dry-run also come from env: SETTINGS_IMPORT_FILE=/path
	// SETTINGS_IMPORT_DRY_RUN=1 app settings:import
	file := os.Getenv("SETTINGS_IMPORT_FILE")
	dryRun := os.Getenv("SETTINGS_IMPORT_DRY_RUN") == "1"
	for _, arg := range c.Args {
		if arg == "--dry-run" || arg == "dry-run" {
			dryRun = true
		} else if file == "" {
			file = arg
		}
	}
	if file == "" {
		return fmt.Errorf("usage: settings:import <export.json> [--dry-run]")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	rows, err := models.ParseOptionImport(data)
	if err != nil {
		return err
	}
	report, err := models.ImportOptions(ctx, rows, dryRun)
	if err != nil {
		return err
	}
	verb := "Imported"
	if dryRun {
		verb = "Would import (dry-run, nothing written)"
	}
	c.Linef("%s %d option(s): %s", verb, len(report.Imported),
		strings.Join(report.Imported, ", "))
	if len(report.SkippedSecret) > 0 {
		c.Linef("Skipped secret-looking key(s): %s", strings.Join(report.SkippedSecret, ", "))
	}
	if len(report.SkippedInvalid) > 0 {
		c.Linef("Skipped invalid row(s): %s", strings.Join(report.SkippedInvalid, ", "))
	}
	if len(report.DroppedFields) > 0 {
		c.Linef("Dropped secret-looking field(s): %s", strings.Join(report.DroppedFields, ", "))
	}
	return nil
}
