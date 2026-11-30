package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// Add an optional Scope of Services to purchase orders: multi-line text that
// the vendor sees on the printed PO, under the description. Existing purchase
// orders keep it blank.
func init() {
	m.Register(func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("purchase_orders")
		if err != nil {
			return err
		}
		collection.Fields.Add(&core.TextField{
			Id:   "text1796058625",
			Name: "scope_of_services",
			Max:  5000,
		})
		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("purchase_orders")
		if err != nil {
			return err
		}
		collection.Fields.RemoveByName("scope_of_services")
		return app.Save(collection)
	})
}
