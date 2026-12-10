package migrations_test

import (
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/ganigeorgiev/fexpr"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"
)

const removeCallerActiveMigration = "1796151405_remove_caller_active_rule_clauses.go"

// callerActiveClause checks that the signed-in caller is active. It is a term
// of a top-level chain of &&, so the migration removes it with the && before it.
const callerActiveClause = " && @request.auth.admin_profiles_via_uid.active = true"

var ruleKinds = []string{"listRule", "viewRule", "createRule", "updateRule", "deleteRule"}

// The clauses the migration removes, by collection (issue 225).
var callerActiveClauseCounts = map[string]int{
	"client_invoicing_information": 5,
	"project_authorization_props":  4,
	"clients":                      3,
	"client_contacts":              3,
	"job_requests":                 2,
	"job_request_allocations":      2,
	"job_attachments":              2,
	"jobs":                         1,
}

// allRules returns every rule of every collection, by "collection.rule". A
// null rule (superusers only) is absent.
func allRules(t *testing.T, app core.App) map[string]string {
	t.Helper()
	collections, err := app.FindAllCollections()
	if err != nil {
		t.Fatal(err)
	}
	rules := map[string]string{}
	for _, c := range collections {
		for i, rule := range []*string{c.ListRule, c.ViewRule, c.CreateRule, c.UpdateRule, c.DeleteRule} {
			if rule != nil {
				rules[c.Name+"."+ruleKinds[i]] = *rule
			}
		}
	}
	return rules
}

// withoutCallerActiveTerm parses rule with fexpr, the parser PocketBase uses,
// and returns its top-level groups without the caller-active term. It fails
// unless the term appears once, at the top level, and every top-level join is
// &&. Then removing the term is the same as replacing it with true.
func withoutCallerActiveTerm(t *testing.T, key, rule string) []fexpr.ExprGroup {
	t.Helper()
	groups, err := fexpr.Parse(rule)
	if err != nil {
		t.Fatalf("%s: %v", key, err)
	}
	var kept []fexpr.ExprGroup
	found := 0
	for i, group := range groups {
		if i > 0 && group.Join != fexpr.JoinAnd {
			t.Fatalf("%s: top-level join %d is %q, not &&", key, i, group.Join)
		}
		if expr, ok := group.Item.(fexpr.Expr); ok &&
			expr.Left.Literal == "@request.auth.admin_profiles_via_uid.active" &&
			expr.Op == fexpr.SignEq && expr.Right.Literal == "true" {
			found++
			continue
		}
		kept = append(kept, group)
	}
	if found != 1 {
		t.Fatalf("%s: found the caller-active term %d times at the top level, want 1", key, found)
	}
	return kept
}

// The migration removes the clause from 22 rules in eight collections and
// changes nothing else. For each changed rule, the new rule is the old rule
// with the clause cut out as text, and fexpr gives the new rule the same
// top-level terms as the old one without the clause. Run with -v to print
// each old and new rule.
func TestRemoveCallerActiveRuleClauses(t *testing.T) {
	app, migration := newAppBeforeMigration(t, removeCallerActiveMigration)
	before := allRules(t, app)
	applyMigration(t, app, migration)
	after := allRules(t, app)

	keys := make([]string, 0, len(before))
	for key := range before {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	if len(after) != len(before) {
		t.Fatalf("the migration changed which rules are set: %d before, %d after", len(before), len(after))
	}

	counts := map[string]int{}
	for _, key := range keys {
		if _, ok := after[key]; !ok {
			t.Fatalf("%s is no longer set", key)
		}
		old, now := before[key], after[key]
		if !strings.Contains(old, "@request.auth.admin_profiles_via_uid") {
			if now != old {
				t.Errorf("%s changed, but had no caller-active clause:\nold: %q\nnew: %q", key, old, now)
			}
			continue
		}
		if n := strings.Count(old, "@request.auth.admin_profiles_via_uid"); n != 1 || strings.Count(old, callerActiveClause) != 1 {
			t.Fatalf("%s: want the clause once, as %q; got %d references:\n%q", key, callerActiveClause, n, old)
		}
		counts[strings.SplitN(key, ".", 2)[0]]++
		t.Logf("%s\nold: %q\nnew: %q", key, old, now)

		if want := strings.Replace(old, callerActiveClause, "", 1); now != want {
			t.Errorf("%s is not the old rule with the clause removed:\nwant %q\ngot  %q", key, want, now)
		}
		newGroups, err := fexpr.Parse(now)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if oldGroups := withoutCallerActiveTerm(t, key, old); !reflect.DeepEqual(oldGroups, newGroups) {
			t.Errorf("%s: the new rule's terms differ from the old rule's without the clause", key)
		}
	}
	if !reflect.DeepEqual(counts, callerActiveClauseCounts) {
		t.Fatalf("clauses removed by collection = %v, want %v", counts, callerActiveClauseCounts)
	}

	for key, rule := range after {
		if strings.Contains(rule, "@request.auth.admin_profiles_via_uid") {
			t.Errorf("%s still checks the caller's admin profile: %q", key, rule)
		}
	}
	// The profiles list rule checks the user named on the record, not the
	// caller, and stays.
	if !strings.Contains(after["profiles.listRule"], "uid.admin_profiles_via_uid.active = true") {
		t.Fatalf("profiles list rule lost its check of the record's user: %q", after["profiles.listRule"])
	}

	// The fixture schema holds the new rules. Later migrations change fields
	// of some of these collections (issue 220 adds who and when to
	// job_attachments), so they run before the comparison. None of them
	// changes a rule, so the checks of the rules below still hold.
	// 1796770672 nulls the create and update rules of
	// project_authorization_props (HR sets limits through a route), so it is
	// left out here; its own test checks it. 1796944024 adds the submission
	// block fields to the profiles update rule, so it is left out too; its
	// own test checks it.
	later := core.MigrationsList{}
	for _, item := range core.AppMigrations.Items() {
		if item.File > removeCallerActiveMigration && item.File != approverLimitsMigration && item.File != submissionBlockMigration {
			later.Add(item)
		}
	}
	if _, err := core.NewMigrationsRunner(app, later).Up(); err != nil {
		t.Fatal(err)
	}
	// A later migration may add a collection with its own rules (issue 226
	// adds job_division_proposals). Those rules are left out below; a rule of
	// a collection that was already there must not change.
	existing := map[string]bool{}
	for key := range before {
		existing[strings.SplitN(key, ".", 2)[0]] = true
	}
	added := map[string]bool{}
	for key := range allRules(t, app) {
		if _, ok := after[key]; !ok {
			if existing[strings.SplitN(key, ".", 2)[0]] {
				t.Fatalf("a later migration set %s", key)
			}
			added[key] = true
		}
	}
	current := func() map[string]string {
		rules := allRules(t, app)
		for key := range added {
			delete(rules, key)
		}
		return rules
	}
	if got := current(); !reflect.DeepEqual(got, after) {
		t.Fatal("a later migration changed a rule")
	}
	names := make([]string, 0, len(callerActiveClauseCounts))
	for name := range callerActiveClauseCounts {
		names = append(names, name)
	}
	sort.Strings(names)

	// Down restores every old rule exactly, and up again gives the new ones.
	if err := migration.Down(app); err != nil {
		t.Fatal(err)
	}
	if got := current(); !reflect.DeepEqual(got, before) {
		t.Fatal("down did not restore the old rules")
	}
	if err := migration.Up(app); err != nil {
		t.Fatal(err)
	}
	if got := current(); !reflect.DeepEqual(got, after) {
		t.Fatal("up after down did not give the new rules")
	}

	// The fixture schema holds the rules after every migration, the one
	// left out above included.
	if _, err := core.NewMigrationsRunner(app, migrationsNamed(t, approverLimitsMigration)).Up(); err != nil {
		t.Fatal(err)
	}
	assertCanonicalCollections(t, app, names...)
}

// Up and down refuse to run when a rule is not the one they expect, and
// change no rule then.
func TestRemoveCallerActiveRuleClausesRefusesDriftedRule(t *testing.T) {
	app, migration := newAppBeforeMigration(t, removeCallerActiveMigration)

	// A rule changed by hand: the clients update rule without the clause.
	clients := migrationCollection(t, app, "clients")
	drifted := strings.Replace(*clients.UpdateRule, callerActiveClause, "", 1)
	clients.UpdateRule = types.Pointer(drifted)
	if err := app.Save(clients); err != nil {
		t.Fatal(err)
	}
	before := allRules(t, app)
	err := migration.Up(app)
	if err == nil || !strings.Contains(err.Error(), "clients.updateRule is not the rule this migration expects") {
		t.Fatalf("up with a drifted rule: err = %v", err)
	}
	if got := allRules(t, app); !reflect.DeepEqual(got, before) {
		t.Fatal("up changed rules although it refused to run")
	}

	// Down after up, with a rule changed by hand since.
	app, migration = newAppBeforeMigration(t, removeCallerActiveMigration)
	applyMigration(t, app, migration)
	jobs := migrationCollection(t, app, "jobs")
	jobs.UpdateRule = types.Pointer(*jobs.UpdateRule + " && @request.auth.id != ''")
	if err := app.Save(jobs); err != nil {
		t.Fatal(err)
	}
	before = allRules(t, app)
	err = migration.Down(app)
	if err == nil || !strings.Contains(err.Error(), "jobs.updateRule is not the rule this migration expects") {
		t.Fatalf("down with a drifted rule: err = %v", err)
	}
	if got := allRules(t, app); !reflect.DeepEqual(got, before) {
		t.Fatal("down changed rules although it refused to run")
	}
}
