package migrations_test

import (
	"strings"
	"testing"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"
)

const approverLimitsMigration = "1796770672_approver_limits_owned_by_hr.go"

// migrationsNamed lists the registered migrations with these file names.
func migrationsNamed(t *testing.T, files ...string) core.MigrationsList {
	t.Helper()
	list := core.MigrationsList{}
	for _, item := range core.AppMigrations.Items() {
		for _, file := range files {
			if item.File == file {
				list.Add(item)
			}
		}
	}
	if len(list.Items()) != len(files) {
		t.Fatalf("migrations %v are not all registered", files)
	}
	return list
}

// Up nulls the create and update rules of both props collections, leaves
// their other rules alone, and gives the fixture schema; down puts the admin
// rules back. The claims table is empty in a migrated blank database, so the
// claim descriptions are not checked here: the fixture claims.csv holds the
// new text.
func TestApproverLimitsOwnedByHRMigration(t *testing.T) {
	app, migration := newAppBeforeMigration(t, approverLimitsMigration)
	before := allRules(t, app)
	applyMigration(t, app, migration)
	after := allRules(t, app)

	for _, collection := range []string{"po_approver_props", "project_authorization_props"} {
		for _, rule := range []string{"createRule", "updateRule"} {
			key := collection + "." + rule
			if _, ok := before[key]; !ok {
				t.Fatalf("%s was not set before the migration", key)
			}
			if rule, ok := after[key]; ok {
				t.Fatalf("%s is still set: %q", key, rule)
			}
			delete(before, key)
		}
	}
	if len(before) != len(after) {
		t.Fatalf("the migration changed other rules: %d before, %d after", len(before), len(after))
	}
	for key, rule := range before {
		if after[key] != rule {
			t.Fatalf("%s changed: %q to %q", key, rule, after[key])
		}
	}
	assertCanonicalCollections(t, app, "po_approver_props", "project_authorization_props")

	if err := migration.Down(app); err != nil {
		t.Fatal(err)
	}
	restored := allRules(t, app)
	for _, key := range []string{"po_approver_props.createRule", "po_approver_props.updateRule", "project_authorization_props.createRule", "project_authorization_props.updateRule"} {
		if !strings.Contains(restored[key], "?= 'admin'") {
			t.Fatalf("down did not restore %s: %q", key, restored[key])
		}
	}
}

// Up refuses to run, and changes nothing, when a rule was changed by hand.
func TestApproverLimitsOwnedByHRMigrationRefusesDriftedRule(t *testing.T) {
	app, migration := newAppBeforeMigration(t, approverLimitsMigration)
	props := migrationCollection(t, app, "project_authorization_props")
	props.UpdateRule = types.Pointer("@request.auth.id != ''")
	if err := app.Save(props); err != nil {
		t.Fatal(err)
	}
	before := allRules(t, app)
	err := migration.Up(app)
	if err == nil || !strings.Contains(err.Error(), "project_authorization_props.updateRule is not the rule this migration expects") {
		t.Fatalf("up with a drifted rule: err = %v", err)
	}
	after := allRules(t, app)
	if after["po_approver_props.createRule"] != before["po_approver_props.createRule"] {
		t.Fatal("up changed a rule although it refused to run")
	}
}
