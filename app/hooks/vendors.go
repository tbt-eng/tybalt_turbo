package hooks

import (
	"net/http"
	"strings"

	"tybalt/errs"
	"tybalt/utilities"

	"github.com/pocketbase/pocketbase/core"
)

// ProcessVendorDefaultCurrency runs on every vendors create and update request,
// such as a save in the vendor editor. A client can never set who changed the
// default currency or when: the request's values are replaced with the stored
// ones (blank on create). When the request changes the default, to a currency
// or to blank, the hook checks the currency and records the caller and the
// time. The pin route (POST /api/vendors/{id}/default_currency) makes the same
// change without these hooks, for callers who can't edit vendors.
func ProcessVendorDefaultCurrency(app core.App, e *core.RecordRequestEvent) error {
	record := e.Record

	oldCurrency := ""
	var oldSetBy any = ""
	var oldSet any = ""
	if !record.IsNew() {
		if original := record.Original(); original != nil {
			oldCurrency = strings.TrimSpace(original.GetString("default_currency"))
			oldSetBy = original.Get("default_currency_set_by")
			oldSet = original.Get("default_currency_set")
		}
	}
	record.Set("default_currency_set_by", oldSetBy)
	record.Set("default_currency_set", oldSet)

	newCurrency := strings.TrimSpace(record.GetString("default_currency"))
	if newCurrency == oldCurrency {
		return nil
	}
	if e.Auth == nil || e.Auth.Id == "" {
		return &errs.HookError{
			Status:  http.StatusUnauthorized,
			Message: "authentication is required",
			Data: map[string]errs.CodeError{
				"global": {Code: "authentication_required", Message: "authentication is required"},
			},
		}
	}
	if err := utilities.ValidateVendorDefaultCurrency(app, newCurrency); err != nil {
		return err
	}
	utilities.SetVendorDefaultCurrency(record, newCurrency, e.Auth.Id)
	return nil
}
