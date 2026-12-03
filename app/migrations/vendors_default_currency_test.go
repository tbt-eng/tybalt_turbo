package migrations_test

import (
	"testing"

	"tybalt/internal/testseed"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

const vendorsDefaultCurrencyMigration = "1796310631_vendors_default_currency.go"

// The migration gives a vendor a default currency only when all of its POs and
// expenses use one foreign currency. A blank currency counts as CAD, and a
// vendor whose records are all CAD gets no default. It runs
// here against the seeded fixtures; the seeded template ran it before the
// fixtures were loaded, so the fixture defaults are as the CSV files set them.
//
// Fixture vendors and what they use (cadcurr00000001 is CAD, usdcurr00000001
// is USD):
//   - z66xe6vqhwtokt4: blank only (CAD), so none
//   - phvendor0000001: one blank expense (CAD), so none
//   - vdcbackfill0001: one USD expense, so USD
//   - yxhycv2ycpvsbt4: blank, USD and CHF, so none
//   - mmgxrnn144767x7: blank and USD, so none (blank counts as CAD)
//   - ctswqva5onxj75q: no POs or expenses, so none
//   - vdcusdvendor001: already USD, with no records, so unchanged
//
// The test changes fixture data at run time: it sets ctvendor0000001 (one
// blank expense, which alone would give no default) to a default of JPY before the
// migration runs, to show that a vendor's existing default is kept.
func TestVendorsDefaultCurrencyBackfill(t *testing.T) {
	app := testseed.NewSeededTestApp(t)

	var migration *core.Migration
	for _, item := range core.AppMigrations.Items() {
		if item.File == vendorsDefaultCurrencyMigration {
			migration = item
		}
	}
	if migration == nil {
		t.Fatal("vendors default currency migration must be registered")
	}

	// Run-time change to fixture data: see the comment above.
	if _, err := app.DB().NewQuery(`
		UPDATE vendors SET default_currency = 'jpycurr00000001' WHERE id = 'ctvendor0000001'
	`).Execute(); err != nil {
		t.Fatal(err)
	}

	// The fields already exist, and Up adds them again without change (a
	// field with the same id replaces the old one), so Up runs the backfill
	// on the fixtures.
	if err := migration.Up(app); err != nil {
		t.Fatal(err)
	}

	assertDefaults(t, app, map[string]string{
		"z66xe6vqhwtokt4": "",
		"phvendor0000001": "",
		"vdcbackfill0001": "usdcurr00000001",
		"yxhycv2ycpvsbt4": "",
		"mmgxrnn144767x7": "",
		"ctswqva5onxj75q": "",
		"vdcusdvendor001": "usdcurr00000001",
		"ctvendor0000001": "jpycurr00000001",
	})

	// The backfill leaves who and when blank.
	for _, id := range []string{"z66xe6vqhwtokt4", "phvendor0000001", "vdcbackfill0001"} {
		vendor, err := app.FindRecordById("vendors", id)
		if err != nil {
			t.Fatal(err)
		}
		if vendor.GetString("default_currency_set_by") != "" || !vendor.GetDateTime("default_currency_set").IsZero() {
			t.Errorf("backfill recorded who or when on vendor %s", id)
		}
	}
}

func assertDefaults(t *testing.T, app core.App, want map[string]string) {
	t.Helper()
	for id, currency := range want {
		var got string
		if err := app.DB().NewQuery(`SELECT default_currency FROM vendors WHERE id = {:id}`).
			Bind(dbx.Params{"id": id}).Row(&got); err != nil {
			t.Fatalf("vendor %s: %v", id, err)
		}
		if got != currency {
			t.Errorf("vendor %s default_currency = %q, want %q", id, got, currency)
		}
	}
}
