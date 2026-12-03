package utilities

import (
	"errors"
	"net/http"
	"strings"

	"tybalt/errs"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"
)

// A vendor's default currency (issue 223) prefills the currency of a new PO or
// expense and raises a warning when a record's currency differs. Blank means
// the default is not known, not CAD.
//
// default_currency_set_by and default_currency_set record who last changed
// the default and when, including a change to blank. Only the server writes
// them, through SetVendorDefaultCurrency. The one-time backfill in migration
// 1796310631_vendors_default_currency.go leaves them blank.

// ValidateVendorDefaultCurrency checks that a currency can be a vendor's
// default: it exists, and it is CAD or a foreign currency with a positive
// rate, so a PO or expense that the default prefills can be saved. A blank id
// is valid and clears the default.
func ValidateVendorDefaultCurrency(app core.App, currencyID string) error {
	currencyID = strings.TrimSpace(currencyID)
	if currencyID == "" {
		return nil
	}
	info, err := ResolveCurrencyInfo(app, currencyID)
	if err != nil {
		if errors.Is(err, ErrCurrencyNotFound) {
			return &errs.HookError{
				Status:  http.StatusBadRequest,
				Message: "invalid default currency",
				Data: map[string]errs.CodeError{
					"default_currency": {Code: "not_found", Message: "currency not found"},
				},
			}
		}
		return err
	}
	if err := RequirePositiveForeignCurrencyRate(info); err != nil {
		return &errs.HookError{
			Status:  http.StatusBadRequest,
			Message: "invalid default currency",
			Data: map[string]errs.CodeError{
				"default_currency": {Code: "missing_rate", Message: "this currency has no exchange rate yet"},
			},
		}
	}
	return nil
}

// SetVendorDefaultCurrency sets a vendor's default currency and records who
// changed it and when. The caller saves the record.
func SetVendorDefaultCurrency(vendor *core.Record, currencyID string, byUID string) {
	vendor.Set("default_currency", strings.TrimSpace(currencyID))
	vendor.Set("default_currency_set_by", byUID)
	vendor.Set("default_currency_set", types.NowDateTime())
}
