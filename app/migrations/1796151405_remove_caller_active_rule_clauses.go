package migrations

import (
	"fmt"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// Remove the clause @request.auth.admin_profiles_via_uid.active = true from
// the collection rules that had it (issue 225). It checks that the signed-in
// caller is active, and a signed-in caller always is: sign-in and token
// refresh refuse an inactive account, and deactivating a person revokes the
// tokens they hold (hooks/admin_profiles.go). Migration
// 1795814551_revoke_inactive_user_tokens.go signed out the people who were
// already inactive, so this one must run after it.
//
// The clause was a back-relation, which PocketBase compiles into a join that
// cannot use an index, so the rules are also cheaper without it.
//
// In every rule the clause is one term of a chain of && at the top level, so
// removing it is the same as replacing it with true. Each rule is written out
// whole, old and new, and the rest of it is unchanged. Up and down each refuse
// to run when a rule is not the one they expect, so a rule changed by hand is
// never overwritten or skipped in silence.
//
// The profiles list rule checks uid.admin_profiles_via_uid.active, the user
// named on the record and not the caller, and stays.

type callerActiveRuleChange struct {
	collection string
	rule       string // listRule, viewRule, createRule, updateRule or deleteRule
	old        string
	new        string
}

var callerActiveRuleChanges = []callerActiveRuleChange{
	{
		collection: "client_invoicing_information",
		rule:       "listRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true",
		new:        "@request.auth.id != ''",
	},
	{
		collection: "client_invoicing_information",
		rule:       "viewRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true",
		new:        "@request.auth.id != ''",
	},
	{
		collection: "client_invoicing_information",
		rule:       "createRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true && (@request.auth.user_claims_via_uid.cid.name ?= 'job' || @request.auth.user_claims_via_uid.cid.name ?= 'time')",
		new:        "@request.auth.id != '' && (@request.auth.user_claims_via_uid.cid.name ?= 'job' || @request.auth.user_claims_via_uid.cid.name ?= 'time')",
	},
	{
		collection: "client_invoicing_information",
		rule:       "updateRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true && @request.auth.user_claims_via_uid.cid.name ?= 'job'",
		new:        "@request.auth.id != '' && @request.auth.user_claims_via_uid.cid.name ?= 'job'",
	},
	{
		collection: "client_invoicing_information",
		rule:       "deleteRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true && @request.auth.user_claims_via_uid.cid.name ?= 'job' && @collection.jobs.invoicing_information != id && @collection.job_requests.invoicing_information != id",
		new:        "@request.auth.id != '' && @request.auth.user_claims_via_uid.cid.name ?= 'job' && @collection.jobs.invoicing_information != id && @collection.job_requests.invoicing_information != id",
	},
	{
		collection: "project_authorization_props",
		rule:       "listRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true && @request.auth.user_claims_via_uid.cid.name ?= 'admin'",
		new:        "@request.auth.id != '' && @request.auth.user_claims_via_uid.cid.name ?= 'admin'",
	},
	{
		collection: "project_authorization_props",
		rule:       "viewRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true && @request.auth.user_claims_via_uid.cid.name ?= 'admin'",
		new:        "@request.auth.id != '' && @request.auth.user_claims_via_uid.cid.name ?= 'admin'",
	},
	{
		collection: "project_authorization_props",
		rule:       "createRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true && @request.auth.user_claims_via_uid.cid.name ?= 'admin'",
		new:        "@request.auth.id != '' && @request.auth.user_claims_via_uid.cid.name ?= 'admin'",
	},
	{
		collection: "project_authorization_props",
		rule:       "updateRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true && @request.auth.user_claims_via_uid.cid.name ?= 'admin'",
		new:        "@request.auth.id != '' && @request.auth.user_claims_via_uid.cid.name ?= 'admin'",
	},
	{
		collection: "clients",
		rule:       "createRule",
		old:        "@request.auth.id != \"\" &&\n@request.auth.user_claims_via_uid.cid.name ?= 'job' && @request.auth.admin_profiles_via_uid.active = true",
		new:        "@request.auth.id != \"\" &&\n@request.auth.user_claims_via_uid.cid.name ?= 'job'",
	},
	{
		collection: "clients",
		rule:       "updateRule",
		old:        "@request.auth.id != \"\" &&\n@request.auth.user_claims_via_uid.cid.name ?= 'job' && @request.auth.admin_profiles_via_uid.active = true",
		new:        "@request.auth.id != \"\" &&\n@request.auth.user_claims_via_uid.cid.name ?= 'job'",
	},
	{
		collection: "clients",
		rule:       "deleteRule",
		old:        "(@request.auth.id != \"\" &&\n@request.auth.user_claims_via_uid.cid.name ?= 'job' &&\n// prevent deletion of clients if there are referencing jobs\n@collection.jobs.client != id) && @request.auth.admin_profiles_via_uid.active = true && @collection.job_requests.client != id && @collection.client_invoicing_information.client != id",
		new:        "(@request.auth.id != \"\" &&\n@request.auth.user_claims_via_uid.cid.name ?= 'job' &&\n// prevent deletion of clients if there are referencing jobs\n@collection.jobs.client != id) && @collection.job_requests.client != id && @collection.client_invoicing_information.client != id",
	},
	{
		collection: "client_contacts",
		rule:       "createRule",
		old:        "@request.auth.id != \"\" &&\n@request.auth.user_claims_via_uid.cid.name ?= 'job' && @request.auth.admin_profiles_via_uid.active = true",
		new:        "@request.auth.id != \"\" &&\n@request.auth.user_claims_via_uid.cid.name ?= 'job'",
	},
	{
		collection: "client_contacts",
		rule:       "updateRule",
		old:        "@request.auth.id != \"\" &&\n@request.auth.user_claims_via_uid.cid.name ?= 'job' && @request.auth.admin_profiles_via_uid.active = true",
		new:        "@request.auth.id != \"\" &&\n@request.auth.user_claims_via_uid.cid.name ?= 'job'",
	},
	{
		collection: "client_contacts",
		rule:       "deleteRule",
		old:        "(@request.auth.id != \"\" &&\n@request.auth.user_claims_via_uid.cid.name ?= 'job' &&\n// prevent deletion of contacts if there are referencing jobs\n@collection.jobs.contact != id) && @request.auth.admin_profiles_via_uid.active = true && @collection.job_requests.contact != id && @collection.client_invoicing_information.contact != id",
		new:        "(@request.auth.id != \"\" &&\n@request.auth.user_claims_via_uid.cid.name ?= 'job' &&\n// prevent deletion of contacts if there are referencing jobs\n@collection.jobs.contact != id) && @collection.job_requests.contact != id && @collection.client_invoicing_information.contact != id",
	},
	{
		collection: "job_requests",
		rule:       "listRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true && (creator = @request.auth.id || @request.auth.user_claims_via_uid.cid.name ?= 'job' || (approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization'))",
		new:        "@request.auth.id != '' && (creator = @request.auth.id || @request.auth.user_claims_via_uid.cid.name ?= 'job' || (approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization'))",
	},
	{
		collection: "job_requests",
		rule:       "viewRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true && (creator = @request.auth.id || @request.auth.user_claims_via_uid.cid.name ?= 'job' || (approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization'))",
		new:        "@request.auth.id != '' && (creator = @request.auth.id || @request.auth.user_claims_via_uid.cid.name ?= 'job' || (approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization'))",
	},
	{
		collection: "job_request_allocations",
		rule:       "listRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true && (request.creator = @request.auth.id || @request.auth.user_claims_via_uid.cid.name ?= 'job' || (request.approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization'))",
		new:        "@request.auth.id != '' && (request.creator = @request.auth.id || @request.auth.user_claims_via_uid.cid.name ?= 'job' || (request.approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization'))",
	},
	{
		collection: "job_request_allocations",
		rule:       "viewRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true && (request.creator = @request.auth.id || @request.auth.user_claims_via_uid.cid.name ?= 'job' || (request.approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization'))",
		new:        "@request.auth.id != '' && (request.creator = @request.auth.id || @request.auth.user_claims_via_uid.cid.name ?= 'job' || (request.approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization'))",
	},
	{
		collection: "job_attachments",
		rule:       "listRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true && ((request != '' && (request.creator = @request.auth.id || request.approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization' || @request.auth.user_claims_via_uid.cid.name ?= 'job')) || (job != '' && (@request.auth.user_claims_via_uid.cid.name ?= 'job' || @request.auth.user_claims_via_uid.cid.name ?= 'admin' || assigned_approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization')))",
		new:        "@request.auth.id != '' && ((request != '' && (request.creator = @request.auth.id || request.approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization' || @request.auth.user_claims_via_uid.cid.name ?= 'job')) || (job != '' && (@request.auth.user_claims_via_uid.cid.name ?= 'job' || @request.auth.user_claims_via_uid.cid.name ?= 'admin' || assigned_approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization')))",
	},
	{
		collection: "job_attachments",
		rule:       "viewRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true && ((request != '' && (request.creator = @request.auth.id || request.approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization' || @request.auth.user_claims_via_uid.cid.name ?= 'job')) || (job != '' && (@request.auth.user_claims_via_uid.cid.name ?= 'job' || @request.auth.user_claims_via_uid.cid.name ?= 'admin' || assigned_approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization')))",
		new:        "@request.auth.id != '' && ((request != '' && (request.creator = @request.auth.id || request.approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization' || @request.auth.user_claims_via_uid.cid.name ?= 'job')) || (job != '' && (@request.auth.user_claims_via_uid.cid.name ?= 'job' || @request.auth.user_claims_via_uid.cid.name ?= 'admin' || assigned_approver = @request.auth.id && @request.auth.user_claims_via_uid.cid.name ?= 'project_authorization')))",
	},
	{
		collection: "jobs",
		rule:       "updateRule",
		old:        "@request.auth.id != '' && @request.auth.admin_profiles_via_uid.active = true && (@request.auth.user_claims_via_uid.cid.name ?= 'job' || (number ~ 'P%' && (manager = @request.auth.id || alternate_manager = @request.auth.id))) && @request.body.number:changed = false && (number ~ 'P%' || (@request.body.client:changed = false && @request.body.project_value:changed = false))",
		new:        "@request.auth.id != '' && (@request.auth.user_claims_via_uid.cid.name ?= 'job' || (number ~ 'P%' && (manager = @request.auth.id || alternate_manager = @request.auth.id))) && @request.body.number:changed = false && (number ~ 'P%' || (@request.body.client:changed = false && @request.body.project_value:changed = false))",
	},
}

func init() {
	m.Register(func(app core.App) error {
		return applyCallerActiveRuleChanges(app, true)
	}, func(app core.App) error {
		return applyCallerActiveRuleChanges(app, false)
	})
}

// applyCallerActiveRuleChanges sets each rule to its new text (up) or its old
// text (down). It fails, and changes nothing, when a rule is not the text it
// expects to replace.
func applyCallerActiveRuleChanges(app core.App, up bool) error {
	collections := map[string]*core.Collection{}
	var order []string
	for _, change := range callerActiveRuleChanges {
		collection, ok := collections[change.collection]
		if !ok {
			var err error
			collection, err = app.FindCollectionByNameOrId(change.collection)
			if err != nil {
				return err
			}
			collections[change.collection] = collection
			order = append(order, change.collection)
		}
		rule, err := callerActiveRulePointer(collection, change.rule)
		if err != nil {
			return err
		}
		from, to := change.old, change.new
		if !up {
			from, to = change.new, change.old
		}
		if *rule == nil || **rule != from {
			got := "null"
			if *rule != nil {
				got = fmt.Sprintf("%q", **rule)
			}
			return fmt.Errorf("%s.%s is not the rule this migration expects to replace: got %s, want %q", change.collection, change.rule, got, from)
		}
		value := to
		*rule = &value
	}
	for _, name := range order {
		if err := app.Save(collections[name]); err != nil {
			return fmt.Errorf("save %s: %w", name, err)
		}
	}
	return nil
}

func callerActiveRulePointer(collection *core.Collection, rule string) (**string, error) {
	switch rule {
	case "listRule":
		return &collection.ListRule, nil
	case "viewRule":
		return &collection.ViewRule, nil
	case "createRule":
		return &collection.CreateRule, nil
	case "updateRule":
		return &collection.UpdateRule, nil
	case "deleteRule":
		return &collection.DeleteRule, nil
	}
	return nil, fmt.Errorf("unknown rule %s", rule)
}
