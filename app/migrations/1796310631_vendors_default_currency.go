package migrations

import (
	"github.com/pocketbase/pocketbase/core"
	m "github.com/pocketbase/pocketbase/migrations"
)

// Give each vendor an optional default currency (issue 223). Turbo uses it to
// prefill the currency of a new PO or expense and to warn when a record's
// currency differs. Blank means the default is not known, not CAD.
//
// default_currency_set_by and default_currency_set record who last changed
// the default and when. Only the server writes them: the vendors request
// hooks and the pin route (POST /api/vendors/{id}/default_currency). They
// stay blank for the vendors that this migration fills in.
//
// The backfill gives a default only to a vendor whose purchase orders and
// expenses all use one foreign currency with a positive rate. A blank
// currency on an old row counts as CAD, as it does everywhere else in Turbo
// (utilities.ResolveCurrencyInfo), so a vendor with blank and USD rows is
// mixed and gets no default.
//
// A vendor whose records are all CAD gets no default either. CAD is the
// starting value of every new PO and expense, so an all-CAD history does not
// show that the vendor bills in CAD: it may be the mistake this field is
// meant to catch. Such a vendor stays blank until someone pins its currency.
// A vendor that already has a default keeps it.
const vendorsDefaultCurrencyBackfillSQL = `
WITH home AS (
  SELECT id FROM currencies WHERE UPPER(TRIM(code)) = 'CAD' ORDER BY id LIMIT 1
),
uses AS (
  SELECT vendor, currency FROM purchase_orders WHERE COALESCE(vendor, '') != ''
  UNION ALL
  SELECT vendor, currency FROM expenses WHERE COALESCE(vendor, '') != ''
),
resolved AS (
  SELECT
    vendor,
    CASE
      WHEN COALESCE(currency, '') = '' THEN COALESCE((SELECT id FROM home), '')
      ELSE currency
    END AS currency
  FROM uses
),
single AS (
  SELECT vendor, MIN(currency) AS currency
  FROM resolved
  GROUP BY vendor
  HAVING COUNT(DISTINCT currency) = 1
)
UPDATE vendors
SET default_currency = (SELECT single.currency FROM single WHERE single.vendor = vendors.id)
WHERE COALESCE(default_currency, '') = ''
  AND id IN (
    SELECT single.vendor
    FROM single
    JOIN currencies c ON c.id = single.currency
    WHERE UPPER(TRIM(c.code)) != 'CAD' AND c.rate > 0
  )
`

func init() {
	m.Register(func(app core.App) error {
		vendors, err := app.FindCollectionByNameOrId("vendors")
		if err != nil {
			return err
		}
		currencies, err := app.FindCollectionByNameOrId("currencies")
		if err != nil {
			return err
		}
		users, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		vendors.Fields.Add(&core.RelationField{
			Id:           "relation1796310631",
			Name:         "default_currency",
			CollectionId: currencies.Id,
			MaxSelect:    1,
		})
		vendors.Fields.Add(&core.RelationField{
			Id:           "relation1796310632",
			Name:         "default_currency_set_by",
			CollectionId: users.Id,
			MaxSelect:    1,
		})
		vendors.Fields.Add(&core.DateField{
			Id:   "date1796310633",
			Name: "default_currency_set",
		})
		if err := app.Save(vendors); err != nil {
			return err
		}

		_, err = app.DB().NewQuery(vendorsDefaultCurrencyBackfillSQL).Execute()
		return err
	}, func(app core.App) error {
		vendors, err := app.FindCollectionByNameOrId("vendors")
		if err != nil {
			return err
		}
		vendors.Fields.RemoveByName("default_currency")
		vendors.Fields.RemoveByName("default_currency_set_by")
		vendors.Fields.RemoveByName("default_currency_set")
		return app.Save(vendors)
	})
}
