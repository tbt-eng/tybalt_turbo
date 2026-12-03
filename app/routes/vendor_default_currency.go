package routes

import (
	"net/http"
	"strings"

	"tybalt/errs"
	"tybalt/utilities"

	"github.com/pocketbase/pocketbase/core"
)

// POST /api/vendors/{id}/default_currency pins a currency as the vendor's
// default from the PO and expense editors (issue 223). Most people who create
// POs and expenses can't edit vendors (the vendors updateRule needs
// payables_admin), so this route makes this one write for them and nothing
// else. It lets in the same callers who may create a PO or an expense: any
// signed-in user, while expense editing is on. The vendor must be Active,
// because a new PO or expense can only use an Active vendor. The currency must
// exist and be CAD or have a positive rate (ValidateVendorDefaultCurrency).
// The route records the caller and the time. It never clears a default; only
// the vendor editor does that.

type vendorDefaultCurrencyRequest struct {
	Currency string `json:"currency"`
}

type vendorDefaultCurrencyResponse struct {
	ID                   string `json:"id"`
	DefaultCurrency      string `json:"default_currency"`
	DefaultCurrencySetBy string `json:"default_currency_set_by"`
	DefaultCurrencySet   string `json:"default_currency_set"`
}

func createPinVendorDefaultCurrencyHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		if e.Auth == nil {
			return e.Error(http.StatusUnauthorized, "authentication is required", nil)
		}
		enabled, err := utilities.IsExpensesEditingEnabled(app)
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to check expense editing", err)
		}
		if !enabled {
			return writeHookError(e, utilities.ErrExpensesEditingDisabled)
		}

		var body vendorDefaultCurrencyRequest
		if err := e.BindBody(&body); err != nil {
			return e.Error(http.StatusBadRequest, "invalid request body", err)
		}
		currencyID := strings.TrimSpace(body.Currency)
		if currencyID == "" {
			return writeHookError(e, &errs.HookError{
				Status:  http.StatusBadRequest,
				Message: "currency is required",
				Data: map[string]errs.CodeError{
					"default_currency": {Code: "required", Message: "choose a currency to pin"},
				},
			})
		}

		vendorID := e.Request.PathValue("id")
		var vendor *core.Record
		err = app.RunInTransaction(func(txApp core.App) error {
			record, err := txApp.FindRecordById("vendors", vendorID)
			if err != nil {
				return &errs.HookError{
					Status:  http.StatusNotFound,
					Message: "vendor not found",
					Data: map[string]errs.CodeError{
						"vendor": {Code: "not_found", Message: "vendor not found"},
					},
				}
			}
			if record.GetString("status") != "Active" {
				return &errs.HookError{
					Status:  http.StatusBadRequest,
					Message: "vendor is not active",
					Data: map[string]errs.CodeError{
						"vendor": {Code: "inactive_vendor", Message: "only an active vendor can get a default currency here"},
					},
				}
			}
			if err := utilities.ValidateVendorDefaultCurrency(txApp, currencyID); err != nil {
				return err
			}
			vendor = record
			// Pinning the current default changes nothing, so the record of
			// who set it stays.
			if strings.TrimSpace(record.GetString("default_currency")) == currencyID {
				return nil
			}
			utilities.SetVendorDefaultCurrency(record, currencyID, e.Auth.Id)
			return txApp.Save(record)
		})
		if err != nil {
			return writeHookError(e, err)
		}

		return e.JSON(http.StatusOK, vendorDefaultCurrencyResponse{
			ID:                   vendor.Id,
			DefaultCurrency:      vendor.GetString("default_currency"),
			DefaultCurrencySetBy: vendor.GetString("default_currency_set_by"),
			DefaultCurrencySet:   vendor.GetString("default_currency_set"),
		})
	}
}
