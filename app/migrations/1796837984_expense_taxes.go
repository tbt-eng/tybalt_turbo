package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// The taxes of an expense: its tax regime, the subtotal before tax and the tax
// amounts in its total. An empty regime means no taxes are recorded, as on
// every expense entered before this migration. There is no backfill. The
// rules are in the expense write path (hooks/expense_taxes.go) and section 7
// of issue 153.
func init() {
	m.Register(func(app core.App) error {
		expenses, err := app.FindCollectionByNameOrId("expenses")
		if err != nil {
			return err
		}
		expenses.Fields.Add(
			&core.SelectField{Name: "tax_regime", Values: []string{"HST", "GST_PST", "NO_CAD_TAX"}, MaxSelect: 1},
			&core.NumberField{Name: "subtotal"},
			&core.NumberField{Name: "hst"},
			&core.NumberField{Name: "gst"},
			&core.NumberField{Name: "pst"},
		)
		return app.Save(expenses)
	}, func(app core.App) error {
		expenses, err := app.FindCollectionByNameOrId("expenses")
		if err != nil {
			return err
		}
		for _, name := range []string{"tax_regime", "subtotal", "hst", "gst", "pst"} {
			expenses.Fields.RemoveByName(name)
		}
		return app.Save(expenses)
	})
}
