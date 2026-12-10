package migrations_test

import (
	"strings"
	"testing"

	"tybalt/internal/testseed"
	"tybalt/utilities"

	"github.com/pocketbase/pocketbase/core"
)

const submissionBlockMigration = "1796944024_submission_block.go"

// The migration turns off every block that legacy Tybalt left, because a
// block now needs a block_alternate and none has one. It runs here against
// the seeded fixtures; the seeded template ran it before the fixtures were
// loaded, so the fixture blocks are as the CSV files set them: Gina
// (sbgina000000001) and Mona (sbmona000000001) are blocked. The fields and
// the template already exist, and Up sets them again without change.
func TestSubmissionBlockMigrationClearsLegacyBlocks(t *testing.T) {
	app := testseed.NewSeededTestApp(t)

	var migration *core.Migration
	for _, item := range core.AppMigrations.Items() {
		if item.File == submissionBlockMigration {
			migration = item
		}
	}
	if migration == nil {
		t.Fatal("submission block migration must be registered")
	}
	if err := migration.Up(app); err != nil {
		t.Fatal(err)
	}

	for _, uid := range []string{"sbgina000000001", "sbmona000000001"} {
		blocked, err := utilities.IsSubmissionBlocked(app, uid)
		if err != nil {
			t.Fatal(err)
		}
		if blocked {
			t.Fatalf("%s is still blocked", uid)
		}
	}

	profiles, err := app.FindCollectionByNameOrId("profiles")
	if err != nil {
		t.Fatal(err)
	}
	if profiles.UpdateRule == nil || !strings.Contains(*profiles.UpdateRule, "@request.body.block_alternate:changed = false") {
		t.Fatal("the profiles update rule must refuse block_alternate")
	}
	enabled, err := utilities.IsNotificationFeatureEnabled(app, "submission_block_alternate_unavailable")
	if err != nil || !enabled {
		t.Fatalf("the notice must be enabled: %v", err)
	}
}
