package routes

import (
	_ "embed" // for go:embed
	"net/http"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

//go:embed vendors.sql
var vendorsQuery string

// vendorRow maps DB row
type vendorRow struct {
	ID                       string `db:"id"`
	Name                     string `db:"name"`
	Alias                    string `db:"alias"`
	DefaultCurrency          string `db:"default_currency"`
	DefaultCurrencySetBy     string `db:"default_currency_set_by"`
	DefaultCurrencySetByName string `db:"default_currency_set_by_name"`
	DefaultCurrencySet       string `db:"default_currency_set"`
	ExpensesCount            int    `db:"expenses_count"`
	PurchaseOrdersCount      int    `db:"purchase_orders_count"`
	Referenced               bool   `db:"referenced"`
}

type Vendor struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Alias string `json:"alias"`
	// DefaultCurrency is the vendor's default currency id, blank when it is
	// not known. The editors prefill a new PO or expense with it and warn
	// when a record's currency differs. The next three fields say who last
	// changed it and when; they are blank for a backfilled default.
	DefaultCurrency          string `json:"default_currency"`
	DefaultCurrencySetBy     string `json:"default_currency_set_by"`
	DefaultCurrencySetByName string `json:"default_currency_set_by_name"`
	DefaultCurrencySet       string `json:"default_currency_set"`
	ExpensesCount            int    `json:"expenses_count"`
	PurchaseOrdersCount      int    `json:"purchase_orders_count"`
	// Referenced is true when any expense or purchase order uses the vendor,
	// so the vendors deleteRule refuses to delete it.
	Referenced bool `json:"referenced"`
}

func createGetVendorsHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		id := e.Request.PathValue("id")

		var rows []vendorRow
		if err := app.DB().NewQuery(vendorsQuery).Bind(dbx.Params{"id": id}).All(&rows); err != nil {
			return e.Error(http.StatusInternalServerError, "failed to execute query: "+err.Error(), err)
		}

		toVendor := func(r vendorRow) Vendor {
			return Vendor(r)
		}

		if id != "" {
			if len(rows) == 0 {
				return e.Error(http.StatusNotFound, "vendor not found", nil)
			}
			return e.JSON(http.StatusOK, toVendor(rows[0]))
		}

		resp := make([]Vendor, len(rows))
		for i, r := range rows {
			resp[i] = toVendor(r)
		}
		return e.JSON(http.StatusOK, resp)
	}
}
