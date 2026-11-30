package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// A revision can change the Scope of Services. The text can be long, so the
// email says only how it changed (added, changed or removed) and the approver
// reads it on the purchase order. Notifications queued before this change have
// no ScopeOfServices key, and index tolerates that where a plain field would
// fail on missingkey=error.
var purchaseOrderRevisionEmailScope = []projectWorkflowEmail{
	{"porevisionappr0", "po_revision_approval_required", "Asks the approver to approve a purchase order again after it was revised",
		"Approval needed: revised purchase order {{.PONumber}}",
		`Hello {{.RecipientName}},

{{.UserName}} revised purchase order {{.PONumber}}, and you are its approver. It was approved before, and it needs approval again.

Description: {{.Description}}{{with index . "PreviousDescription"}}
Previous description: {{.}}{{end}}{{with index . "ScopeOfServices"}}
Scope of Services: {{.}}{{end}}
Vendor: {{.VendorName}}{{with index . "Job"}}
Job: {{.}}{{end}}{{with index . "PreviousJob"}}
Previous job: {{.}}{{end}}{{with index . "PreviousDivision"}}
Division: {{index $ "Division"}}
Previous division: {{.}}{{end}}{{with index . "PreviousCategory"}}
Category: {{or (index $ "Category") "none"}}
Previous category: {{.}}{{end}}
Revised total: {{.Total}}{{with index . "PreviousTotal"}}
Previous total: {{.}}{{end}}{{with index . "Attachment"}}
Attachment: {{.}}{{end}}

No expenses can be added to it until it is approved. You may review it, then approve or reject it here:

{{.ActionURL}}`},
}

func init() {
	m.Register(func(app core.App) error {
		return replaceProjectWorkflowEmails(app, nil, purchaseOrderRevisionEmailScope)
	}, func(app core.App) error {
		return replaceProjectWorkflowEmails(app, nil, purchaseOrderRevisionEmailDetails)
	})
}
