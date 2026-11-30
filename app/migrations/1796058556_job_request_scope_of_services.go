package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// Give project requests an optional Scope of Services: the work described in
// more detail than the description, printed under it on the Project
// Authorization that the client signs. Staff format it with spaces and line
// breaks, so it is stored as typed. Requests saved before this have none.
// Only a field is added: collection rules are left unchanged.
func init() {
	m.Register(func(app core.App) error {
		requests, err := app.FindCollectionByNameOrId("job_requests")
		if err != nil {
			return err
		}
		requests.Fields.Add(&core.TextField{
			Id:   "text1796058556",
			Name: "scope_of_services",
			Max:  5000,
		})
		return app.Save(requests)
	}, func(app core.App) error {
		requests, err := app.FindCollectionByNameOrId("job_requests")
		if err != nil {
			return err
		}
		requests.Fields.RemoveByName("scope_of_services")
		return app.Save(requests)
	})
}
