package routes

import (
	"net/http"

	"tybalt/utilities"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

// The vendor invoice behind an expense and every expense that shares it, so
// the people splitting or approving an invoice can see which expenses a change
// affects. See the vendor invoice section of descriptions/expense_documents.md.

type vendorInvoicePart struct {
	ID            string  `db:"id" json:"id"`
	PONumber      string  `db:"po_number" json:"po_number"`
	Date          string  `db:"date" json:"date"`
	Total         float64 `db:"total" json:"total"`
	ForName       string  `db:"for_name" json:"for_name"`
	EnteredByName string  `db:"entered_by_name" json:"entered_by_name"`
	Submitted     bool    `db:"submitted" json:"submitted"`
	Approved      string  `db:"approved" json:"approved"`
	Committed     string  `db:"committed" json:"committed"`
	Rejected      string  `db:"rejected" json:"rejected"`
	// The part's taxes. An empty regime means none are recorded.
	TaxRegime string  `db:"tax_regime" json:"tax_regime"`
	HST       float64 `db:"hst" json:"hst"`
	GST       float64 `db:"gst" json:"gst"`
	PST       float64 `db:"pst" json:"pst"`
	// CanOpen is true when the viewer may open this expense. Other parts are
	// listed without a link.
	CanOpen bool `db:"can_open" json:"can_open"`
}

type vendorInvoiceView struct {
	Document       string  `db:"document" json:"document"`
	Number         string  `db:"vendor_invoice_number" json:"vendor_invoice_number"`
	Date           string  `db:"vendor_invoice_date" json:"vendor_invoice_date"`
	Total          float64 `db:"vendor_invoice_total" json:"vendor_invoice_total"`
	CurrencyCode   string  `db:"currency_code" json:"currency_code"`
	RecordedByName string  `db:"recorded_by_name" json:"recorded_by_name"`
	Recorded       string  `db:"vendor_invoice_recorded" json:"vendor_invoice_recorded"`
	Allocated      float64 `db:"-" json:"allocated"`
	// The taxes the non-rejected expenses on the invoice add up to, to compare
	// with the tax printed on the invoice. UntaxedParts counts those expenses
	// that have no taxes recorded, which the sums leave out.
	AllocatedHST float64             `db:"-" json:"allocated_hst"`
	AllocatedGST float64             `db:"-" json:"allocated_gst"`
	AllocatedPST float64             `db:"-" json:"allocated_pst"`
	UntaxedParts int                 `db:"-" json:"untaxed_parts"`
	Parts        []vendorInvoicePart `db:"-" json:"parts"`
}

const vendorInvoiceViewQuery = `
SELECT ed.id AS document,
  COALESCE(ed.vendor_invoice_number, '') AS vendor_invoice_number,
  COALESCE(ed.vendor_invoice_date, '') AS vendor_invoice_date,
  COALESCE(ed.vendor_invoice_total, 0) AS vendor_invoice_total,
  COALESCE(c.code, '') AS currency_code,
  TRIM(COALESCE(p.given_name, '') || ' ' || COALESCE(p.surname, '')) AS recorded_by_name,
  COALESCE(ed.vendor_invoice_recorded, '') AS vendor_invoice_recorded
FROM expense_documents ed
LEFT JOIN currencies c ON c.id = ed.vendor_invoice_currency
LEFT JOIN profiles p ON p.uid = ed.vendor_invoice_recorded_by
WHERE ed.id = {:document}
`

// The visibility predicate is the one the expense list and details use.
var vendorInvoicePartsQuery = `
SELECT e.id,
  COALESCE(po.po_number, '') AS po_number,
  e.date,
  CAST(e.total AS REAL) AS total,
  TRIM(COALESCE(pu.given_name, '') || ' ' || COALESCE(pu.surname, '')) AS for_name,
  TRIM(COALESCE(pc.given_name, '') || ' ' || COALESCE(pc.surname, '')) AS entered_by_name,
  e.submitted,
  COALESCE(e.approved, '') AS approved,
  COALESCE(e.committed, '') AS committed,
  COALESCE(e.rejected, '') AS rejected,
  COALESCE(e.tax_regime, '') AS tax_regime,
  CAST(COALESCE(e.hst, 0) AS REAL) AS hst,
  CAST(COALESCE(e.gst, 0) AS REAL) AS gst,
  CAST(COALESCE(e.pst, 0) AS REAL) AS pst,
  CASE WHEN (` + expenseVisibilityPredicate + ` OR ({:has_admin} = 1 AND e.committed != '')) THEN 1 ELSE 0 END AS can_open
FROM expenses e
LEFT JOIN purchase_orders po ON po.id = e.purchase_order
LEFT JOIN profiles pu ON pu.uid = e.uid
LEFT JOIN profiles pc ON pc.uid = e.creator
WHERE e.attachment_document = {:document}
ORDER BY e.date, e.created
`

// createGetExpenseVendorInvoiceHandler returns the vendor invoice behind an
// expense the viewer can see, and every expense on it.
func createGetExpenseVendorInvoiceHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		auth := e.Auth
		if auth == nil {
			return e.Error(http.StatusUnauthorized, "unauthorized", nil)
		}
		params, err := expenseVisibilityParams(app, auth)
		if err != nil {
			return e.Error(http.StatusInternalServerError, "error checking expense visibility claims", err)
		}
		hasAdmin, err := utilities.HasClaim(app, auth, "admin")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "error checking expense visibility claims", err)
		}
		params["id"] = e.Request.PathValue("id")
		params["has_admin"] = boolToInt(hasAdmin)

		var expense struct {
			Document string `db:"attachment_document"`
		}
		err = app.DB().NewQuery(`SELECT COALESCE(e.attachment_document, '') AS attachment_document FROM expenses e
			WHERE e.id = {:id} AND (` + expenseVisibilityPredicate + ` OR ({:has_admin} = 1 AND e.committed != ''))`).
			Bind(params).One(&expense)
		if err != nil {
			return e.Error(http.StatusNotFound, "expense not found or not authorized", err)
		}
		if expense.Document == "" {
			return e.JSON(http.StatusOK, vendorInvoiceView{Parts: []vendorInvoicePart{}})
		}

		view, err := buildVendorInvoiceView(app, expense.Document, params)
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to load the invoice", err)
		}
		return e.JSON(http.StatusOK, view)
	}
}

// buildVendorInvoiceView loads a document's invoice details and every expense
// on it. params carries the caller's expense visibility inputs.
func buildVendorInvoiceView(app core.App, documentID string, params dbx.Params) (vendorInvoiceView, error) {
	var view vendorInvoiceView
	if err := app.DB().NewQuery(vendorInvoiceViewQuery).Bind(dbx.Params{"document": documentID}).One(&view); err != nil {
		return view, err
	}
	params["document"] = documentID
	view.Parts = []vendorInvoicePart{}
	if err := app.DB().NewQuery(vendorInvoicePartsQuery).Bind(params).All(&view.Parts); err != nil {
		return view, err
	}
	var cents, hst, gst, pst int64
	for _, part := range view.Parts {
		if part.Rejected != "" {
			continue
		}
		cents += utilities.CurrencyAmountToCents(part.Total)
		if part.TaxRegime == "" {
			view.UntaxedParts++
			continue
		}
		hst += utilities.CurrencyAmountToCents(part.HST)
		gst += utilities.CurrencyAmountToCents(part.GST)
		pst += utilities.CurrencyAmountToCents(part.PST)
	}
	view.Allocated = float64(cents) / 100
	view.AllocatedHST = float64(hst) / 100
	view.AllocatedGST = float64(gst) / 100
	view.AllocatedPST = float64(pst) / 100
	return view, nil
}

// createGetVendorInvoiceByFileHashHandler finds the invoice already uploaded
// with this file, by its SHA-256 hash, so the expense editor can show and
// prefill it before a bookkeeper saves a second expense against it. Only
// bookkeepers may reuse an uploaded file, so only they may look one up. An
// empty response means the file is new or not on any expense.
func createGetVendorInvoiceByFileHashHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		auth := e.Auth
		if auth == nil {
			return e.Error(http.StatusUnauthorized, "unauthorized", nil)
		}
		hasBookKeeper, err := utilities.HasClaim(app, auth, "book_keeper")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "error checking claims", err)
		}
		if !hasBookKeeper {
			return e.Error(http.StatusForbidden, "book_keeper claim required", nil)
		}
		params, err := expenseVisibilityParams(app, auth)
		if err != nil {
			return e.Error(http.StatusInternalServerError, "error checking expense visibility claims", err)
		}
		hasAdmin, err := utilities.HasClaim(app, auth, "admin")
		if err != nil {
			return e.Error(http.StatusInternalServerError, "error checking expense visibility claims", err)
		}
		params["has_admin"] = boolToInt(hasAdmin)

		var document struct {
			ID string `db:"id"`
		}
		err = app.DB().NewQuery(`SELECT ed.id FROM expense_documents ed
			WHERE ed.attachment_hash = {:hash}
			  AND EXISTS (SELECT 1 FROM expenses e WHERE e.attachment_document = ed.id)
			LIMIT 1`).Bind(dbx.Params{"hash": e.Request.PathValue("hash")}).One(&document)
		if err != nil {
			return e.JSON(http.StatusOK, vendorInvoiceView{Parts: []vendorInvoicePart{}})
		}
		view, err := buildVendorInvoiceView(app, document.ID, params)
		if err != nil {
			return e.Error(http.StatusInternalServerError, "failed to load the invoice", err)
		}
		return e.JSON(http.StatusOK, view)
	}
}
