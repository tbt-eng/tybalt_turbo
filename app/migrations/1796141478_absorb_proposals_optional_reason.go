package migrations

import (
	"fmt"

	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// Make the reason on an absorb proposal optional. It is often obvious when
// the records are clear duplicates. The limit of 1000 characters stays.
func init() {
	m.Register(func(app core.App) error {
		return setAbsorbProposalReasonRequired(app, false)
	}, func(app core.App) error {
		return setAbsorbProposalReasonRequired(app, true)
	})
}

func setAbsorbProposalReasonRequired(app core.App, required bool) error {
	collection, err := app.FindCollectionByNameOrId("absorb_proposals")
	if err != nil {
		return err
	}
	field, ok := collection.Fields.GetByName("reason").(*core.TextField)
	if !ok {
		return fmt.Errorf("absorb_proposals.reason is not a text field")
	}
	field.Required = required
	return app.Save(collection)
}
