package migrations

import (
	"fmt"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// HR, not admin, sets PO approver limits (po_approver_props) and project
// approval limits (project_authorization_props). HR does it through the
// routes in routes/approver_limits.go, which also give and take the
// po_approver and project_authorization claims with the limits. This
// migration closes the old way in: the create and update rules of both props
// collections become null, so only a superuser can write them through the
// collection API. List and view are unchanged (po_approver_props has none;
// project_authorization_props stays admin-only, and HR reads limits through
// the routes). Delete was already null on both.
//
// Giving and taking a claim as a side effect of a limit is a somewhat
// circuitous way to keep the two together; see
// descriptions/approver_claims_and_limits.md.
//
// It also rewrites four claim descriptions, which admins read on the Claims
// screen and Help chat reads to say who can do a task.
//
// Up and down refuse to run when a rule is not the text they expect, so a
// rule changed by hand is never overwritten in silence.

const poApproverPropsAdminRule = "@request.auth.id != \"\" &&\n@request.auth.user_claims_via_uid.cid.name ?= 'admin'"
const projectAuthorizationPropsAdminRule = "@request.auth.id != '' && @request.auth.user_claims_via_uid.cid.name ?= 'admin'"

var approverLimitRuleChanges = []struct {
	collection string
	old        string
}{
	{"po_approver_props", poApproverPropsAdminRule},
	{"project_authorization_props", projectAuthorizationPropsAdminRule},
}

var approverLimitClaimDescriptions = []struct{ name, before, after string }{
	{"admin",
		"System administrator: can edit admin profiles, assign claims and approval limits, see committed time sheets and expenses, renumber or delete jobs, and manage currencies, rate sheet rates, machine secrets and attachment audits.",
		"System administrator: can edit admin profiles, assign claims other than po_approver and project_authorization, see committed time sheets and expenses, renumber or delete jobs, and manage currencies, rate sheet rates, machine secrets and attachment audits."},
	{"hr",
		"Can view all admin profiles and edit their HR fields: active status, job title, phone, default branch, charge-out rate, salary, payroll ID, time off opening balances and time sheet settings.",
		"Can view all admin profiles and edit their HR fields: active status, job title, phone, default branch, charge-out rate, salary, payroll ID, time off opening balances and time sheet settings. Sets and removes PO approver limits and divisions and project approval limits, which gives or takes the po_approver and project_authorization claims."},
	{"po_approver",
		"Can be chosen as a PO approver and approve POs up to the limits that an admin sets for them, for each kind of PO and for their divisions. With no limits, the claim does nothing.",
		"Can be chosen as a PO approver and approve POs up to the limits that HR sets for them, for each kind of PO and for their divisions. HR gives this claim by setting the limits and takes it away by removing them."},
	{"project_authorization",
		"Can be chosen to approve project requests and project value changes when the full project value is within the holder's limit. An admin must set that limit, or the claim does nothing.",
		"Can be chosen to approve project requests and project value changes when the full project value is within the holder's limit. HR gives this claim by setting that limit and takes it away by removing it."},
}

func init() {
	m.Register(func(app core.App) error {
		if err := setApproverLimitRules(app, true); err != nil {
			return err
		}
		return setApproverLimitClaimDescriptions(app, true)
	}, func(app core.App) error {
		if err := setApproverLimitRules(app, false); err != nil {
			return err
		}
		return setApproverLimitClaimDescriptions(app, false)
	})
}

// setApproverLimitRules sets create and update to null (up) or back to the
// admin rule (down). It checks every rule before it saves any.
func setApproverLimitRules(app core.App, up bool) error {
	collections := make([]*core.Collection, 0, len(approverLimitRuleChanges))
	for _, change := range approverLimitRuleChanges {
		collection, err := app.FindCollectionByNameOrId(change.collection)
		if err != nil {
			return err
		}
		for _, rule := range []struct {
			name  string
			value **string
		}{{"createRule", &collection.CreateRule}, {"updateRule", &collection.UpdateRule}} {
			current := *rule.value
			if up {
				if current == nil || *current != change.old {
					return fmt.Errorf("%s.%s is not the rule this migration expects to replace: got %s, want %q", change.collection, rule.name, describeRule(current), change.old)
				}
				*rule.value = nil
				continue
			}
			if current != nil {
				return fmt.Errorf("%s.%s is not the rule this migration expects to replace: got %s, want null", change.collection, rule.name, describeRule(current))
			}
			old := change.old
			*rule.value = &old
		}
		collections = append(collections, collection)
	}
	for _, collection := range collections {
		if err := app.Save(collection); err != nil {
			return fmt.Errorf("save %s: %w", collection.Name, err)
		}
	}
	return nil
}

func describeRule(rule *string) string {
	if rule == nil {
		return "null"
	}
	return fmt.Sprintf("%q", *rule)
}

// setApproverLimitClaimDescriptions changes a description only when it is the
// text this migration expects, so a description edited by hand stays.
func setApproverLimitClaimDescriptions(app core.App, up bool) error {
	for _, claim := range approverLimitClaimDescriptions {
		from, to := claim.before, claim.after
		if !up {
			from, to = claim.after, claim.before
		}
		if _, err := app.DB().NewQuery(`
			UPDATE claims
			SET description = {:to}, updated = strftime('%Y-%m-%d %H:%M:%fZ', 'now')
			WHERE name = {:name} AND description = {:from}
		`).Bind(dbx.Params{"name": claim.name, "from": from, "to": to}).Execute(); err != nil {
			return err
		}
	}
	return nil
}
