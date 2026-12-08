package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"tybalt/internal/testutils"
	"tybalt/utilities"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/tests"
)

// Taxes on the expense (issue 153, section 7). Fixtures: time@test.com
// (rzr98oadsp9qc11) owns the active One-Time PO poa1ctvbrnch001 (132.10) and
// may claim personal reimbursements; u_mileage_valid has valid vehicle
// insurance. See expense_vendor_invoice_test.go for the other helpers.

func TestDefaultTaxCents(t *testing.T) {
	cases := []struct {
		name string
		got  int64
		want int64
	}{
		{"HST on 113.00", utilities.DefaultHSTCents(11300), 1300},
		{"HST on 600.00", utilities.DefaultHSTCents(60000), 6903},
		{"HST on 530.00", utilities.DefaultHSTCents(53000), 6097},
		{"HST on 16.27", utilities.DefaultHSTCents(1627), 187},
		{"HST on 0.50 rounds 5.75 cents up", utilities.DefaultHSTCents(50), 6},
		{"GST on 112.00 less 7.00 PST", utilities.DefaultGSTCents(11200, 700), 500},
		{"GST on 112.00 with no PST", utilities.DefaultGSTCents(11200, 0), 533},
		{"half a cent rounds up", utilities.IncludedTaxCents(1, 1, 2), 1},
		{"less than half a cent rounds down", utilities.IncludedTaxCents(49, 1, 100), 0},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %d; want %d", c.name, c.got, c.want)
		}
	}
}

func TestCheckExpenseTaxes(t *testing.T) {
	type taxes = utilities.ExpenseTaxes
	cases := []struct {
		name  string
		taxes taxes
		total int64
		field string
		code  string
	}{
		{"HST adds up", taxes{Regime: "HST", Subtotal: 10000, HST: 1300}, 11300, "", ""},
		{"HST a cent short", taxes{Regime: "HST", Subtotal: 10000, HST: 1299}, 11300, "subtotal", "taxes_do_not_add_up"},
		{"HST with GST", taxes{Regime: "HST", Subtotal: 9900, HST: 1300, GST: 100}, 11300, "gst", "not_in_regime"},
		{"HST with PST", taxes{Regime: "HST", Subtotal: 9900, HST: 1300, PST: 100}, 11300, "pst", "not_in_regime"},
		{"GST and PST add up", taxes{Regime: "GST_PST", Subtotal: 10000, GST: 500, PST: 700}, 11200, "", ""},
		{"GST and PST with HST", taxes{Regime: "GST_PST", Subtotal: 9900, HST: 100, GST: 500, PST: 700}, 11200, "hst", "not_in_regime"},
		{"GST and PST a cent over", taxes{Regime: "GST_PST", Subtotal: 10001, GST: 500, PST: 700}, 11200, "subtotal", "taxes_do_not_add_up"},
		{"no Canadian tax adds up", taxes{Regime: "NO_CAD_TAX", Subtotal: 5000}, 5000, "", ""},
		{"no Canadian tax with HST", taxes{Regime: "NO_CAD_TAX", Subtotal: 4000, HST: 1000}, 5000, "hst", "not_in_regime"},
		{"no Canadian tax with a different subtotal", taxes{Regime: "NO_CAD_TAX", Subtotal: 4999}, 5000, "subtotal", "taxes_do_not_add_up"},
		{"a negative tax", taxes{Regime: "HST", Subtotal: 11400, HST: -100}, 11300, "hst", "negative"},
		{"no regime", taxes{Subtotal: 11300}, 11300, "tax_regime", "required"},
		{"an unknown regime", taxes{Regime: "VAT", Subtotal: 11300}, 11300, "tax_regime", "invalid"},
	}
	for _, c := range cases {
		problems := utilities.CheckExpenseTaxes(c.taxes, c.total)
		if c.field == "" {
			if len(problems) != 0 {
				t.Errorf("%s: unexpected problems %+v", c.name, problems)
			}
			continue
		}
		if len(problems) == 0 || problems[0].Field != c.field || problems[0].Code != c.code {
			t.Errorf("%s: problems = %+v; want %s %s first", c.name, problems, c.field, c.code)
		}
	}
	problems := utilities.CheckExpenseTaxes(taxes{Regime: "HST", Subtotal: 10000, HST: 1299}, 11300)
	if want := "The subtotal and taxes add up to 112.99, 0.01 less than the total of 113.00."; problems[0].Message != want {
		t.Errorf("message = %q; want %q", problems[0].Message, want)
	}
}

// withDefaultTaxes adds the HST default taxes of fields["total"], as the
// expense editor fills them in, to an expense request that has no tax_regime
// key, because every expense with taxes needs them on each save. The multipart
// helpers in expenses_test.go call it, as they add vendor invoice details.
// Tests of the tax rules set the fields themselves; a tax_regime of "" sends
// no taxes.
func withDefaultTaxes(fields map[string]string) map[string]string {
	if _, ok := fields["tax_regime"]; ok || !utilities.ExpensePaymentTypeHasTaxes(fields["payment_type"]) {
		return fields
	}
	total, err := strconv.ParseFloat(fields["total"], 64)
	if err != nil {
		return fields
	}
	totalCents := utilities.CurrencyAmountToCents(total)
	hst := utilities.DefaultHSTCents(totalCents)
	result := make(map[string]string, len(fields)+3)
	for key, value := range fields {
		result[key] = value
	}
	result["tax_regime"] = "HST"
	result["subtotal"] = fmt.Sprintf("%.2f", float64(totalCents-hst)/100)
	result["hst"] = fmt.Sprintf("%.2f", float64(hst)/100)
	return result
}

// taxedOnAccountFields is an on-account expense by the PO owner, with its
// invoice details, and the given total and tax fields.
func taxedOnAccountFields(description, total string, taxes map[string]string) map[string]string {
	fields := vendorInvoiceExpenseFields(description, total, map[string]string{
		"vendor_invoice_number": "TAX-" + strings.ReplaceAll(description, " ", "-"),
		"vendor_invoice_date":   "2024-08-30",
		"vendor_invoice_total":  total,
	})
	// Replace the default taxes with the ones under test.
	for _, key := range []string{"tax_regime", "subtotal", "hst", "gst", "pst"} {
		delete(fields, key)
	}
	for key, value := range taxes {
		fields[key] = value
	}
	return fields
}

func expenseTaxValues(t *testing.T, app *tests.TestApp, id string) (string, [4]float64) {
	t.Helper()
	expense, err := app.FindRecordById("expenses", id)
	if err != nil {
		t.Fatal(err)
	}
	return expense.GetString("tax_regime"), [4]float64{
		expense.GetFloat("subtotal"), expense.GetFloat("hst"), expense.GetFloat("gst"), expense.GetFloat("pst"),
	}
}

func TestExpenseTaxesOnSave(t *testing.T) {
	ownerToken, err := testutils.GenerateRecordToken("users", "time@test.com")
	if err != nil {
		t.Fatal(err)
	}

	accepted := []struct {
		name   string
		total  string
		taxes  map[string]string
		regime string
		want   [4]float64
	}{
		{"HST", "113", map[string]string{"tax_regime": "HST", "subtotal": "100", "hst": "13"}, "HST", [4]float64{100, 13, 0, 0}},
		{"GST and PST", "112", map[string]string{"tax_regime": "GST_PST", "subtotal": "100", "gst": "5", "pst": "7"}, "GST_PST", [4]float64{100, 0, 5, 7}},
		{"PST only", "108", map[string]string{"tax_regime": "GST_PST", "subtotal": "100", "gst": "0", "pst": "8"}, "GST_PST", [4]float64{100, 0, 0, 8}},
		{"no Canadian tax", "50", map[string]string{"tax_regime": "NO_CAD_TAX", "subtotal": "50"}, "NO_CAD_TAX", [4]float64{50, 0, 0, 0}},
		// 14.40 + 1.87 is 16.270000000000003 as floats; in cents it is exact.
		{"a cent-exact split of 16.27", "16.27", map[string]string{"tax_regime": "HST", "subtotal": "14.40", "hst": "1.87"}, "HST", [4]float64{14.40, 1.87, 0, 0}},
	}
	for i, c := range accepted {
		t.Run("accepts "+c.name, func(t *testing.T) {
			app := testutils.SetupTestApp(t)
			t.Cleanup(app.Cleanup)
			status, body, id := postVendorInvoiceExpense(t, app, ownerToken,
				taxedOnAccountFields("accepted "+c.name, c.total, c.taxes), pngContent(byte(100+i)))
			if status != http.StatusOK {
				t.Fatalf("create failed: %d %s", status, body)
			}
			regime, amounts := expenseTaxValues(t, app, id)
			if regime != c.regime || amounts != c.want {
				t.Fatalf("stored %s %v; want %s %v", regime, amounts, c.regime, c.want)
			}
		})
	}

	refused := []struct {
		name  string
		total string
		taxes map[string]string
		want  string
	}{
		{"HST a cent short", "113", map[string]string{"tax_regime": "HST", "subtotal": "100", "hst": "12.99"},
			`"subtotal":{"code":"taxes_do_not_add_up","message":"The subtotal and taxes add up to 112.99, 0.01 less than the total of 113.00."`},
		{"HST with GST", "113", map[string]string{"tax_regime": "HST", "subtotal": "95", "hst": "13", "gst": "5"},
			`"gst":{"code":"not_in_regime"`},
		{"GST and PST with HST", "112", map[string]string{"tax_regime": "GST_PST", "subtotal": "99", "hst": "1", "gst": "5", "pst": "7"},
			`"hst":{"code":"not_in_regime"`},
		{"GST and PST that don't add up", "112", map[string]string{"tax_regime": "GST_PST", "subtotal": "100", "gst": "5.33", "pst": "7"},
			`"code":"taxes_do_not_add_up"`},
		{"no Canadian tax with PST", "50", map[string]string{"tax_regime": "NO_CAD_TAX", "subtotal": "45", "pst": "5"},
			`"pst":{"code":"not_in_regime"`},
		{"no Canadian tax with a different subtotal", "50", map[string]string{"tax_regime": "NO_CAD_TAX", "subtotal": "49.99"},
			`"code":"taxes_do_not_add_up"`},
		{"a negative amount", "113", map[string]string{"tax_regime": "HST", "subtotal": "114", "hst": "-1"},
			`"hst":{"code":"negative"`},
		{"no taxes", "113", map[string]string{"tax_regime": ""},
			`"tax_regime":{"code":"required"`},
	}
	for i, c := range refused {
		t.Run("refuses "+c.name, func(t *testing.T) {
			app := testutils.SetupTestApp(t)
			t.Cleanup(app.Cleanup)
			status, body, _ := postVendorInvoiceExpense(t, app, ownerToken,
				taxedOnAccountFields("refused "+c.name, c.total, c.taxes), pngContent(byte(150+i)))
			if status != http.StatusBadRequest || !strings.Contains(body, c.want) {
				t.Fatalf("expected %s, got %d %s", c.want, status, body)
			}
		})
	}

	t.Run("an expense saved without taxes needs them on its next save", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		t.Cleanup(app.Cleanup)
		status, body, id := postVendorInvoiceExpense(t, app, ownerToken,
			taxedOnAccountFields("taxed then cleared", "113",
				map[string]string{"tax_regime": "HST", "subtotal": "100", "hst": "13"}), pngContent(200))
		if status != http.StatusOK {
			t.Fatalf("create failed: %d %s", status, body)
		}
		// Clear the taxes of the expense this test just created, as on an
		// expense saved before taxes existed. No fixture row changes.
		if _, err := app.DB().Update("expenses",
			dbx.Params{"tax_regime": "", "subtotal": 0, "hst": 0, "gst": 0, "pst": 0},
			dbx.HashExp{"id": id}).Execute(); err != nil {
			t.Fatal(err)
		}
		headers := map[string]string{"Authorization": ownerToken, "Content-Type": "application/json"}
		res := performTestAPIRequest(t, app, http.MethodPatch, "/api/expenses/"+id,
			strings.NewReader(`{"description": "an unrelated correction"}`), headers)
		if res.Code != http.StatusBadRequest || !strings.Contains(res.Body.String(), `"tax_regime":{"code":"required"`) {
			t.Fatalf("expected taxes to be required, got %d %s", res.Code, res.Body.String())
		}
		res = performTestAPIRequest(t, app, http.MethodPatch, "/api/expenses/"+id,
			strings.NewReader(`{"description": "an unrelated correction", "tax_regime": "HST", "subtotal": 100, "hst": 13}`), headers)
		mustStatus(t, res, http.StatusOK)
		// A later save that leaves the taxes out keeps the stored ones.
		res = performTestAPIRequest(t, app, http.MethodPatch, "/api/expenses/"+id,
			strings.NewReader(`{"description": "another correction"}`), headers)
		mustStatus(t, res, http.StatusOK)
		if regime, amounts := expenseTaxValues(t, app, id); regime != "HST" || amounts != [4]float64{100, 13, 0, 0} {
			t.Fatalf("stored %s %v; want HST [100 13 0 0]", regime, amounts)
		}
	})

	t.Run("submit doesn't check taxes", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		t.Cleanup(app.Cleanup)
		status, body, id := postVendorInvoiceExpense(t, app, ownerToken,
			taxedOnAccountFields("submitted untaxed", "113",
				map[string]string{"tax_regime": "HST", "subtotal": "100", "hst": "13"}), pngContent(201))
		if status != http.StatusOK {
			t.Fatalf("create failed: %d %s", status, body)
		}
		// As above: this test's own expense, made to look like one saved
		// before taxes existed.
		if _, err := app.DB().Update("expenses",
			dbx.Params{"tax_regime": "", "subtotal": 0, "hst": 0, "gst": 0, "pst": 0},
			dbx.HashExp{"id": id}).Execute(); err != nil {
			t.Fatal(err)
		}
		res := performTestAPIRequest(t, app, http.MethodPost, "/api/expenses/"+id+"/submit", nil,
			map[string]string{"Authorization": ownerToken})
		mustStatus(t, res, http.StatusOK)
	})
}

func TestExpenseTaxesExemptPaymentTypes(t *testing.T) {
	ownerToken, err := testutils.GenerateRecordToken("users", "time@test.com")
	if err != nil {
		t.Fatal(err)
	}
	mileageToken, err := testutils.GenerateRecordToken("users", "u_mileage_valid@example.com")
	if err != nil {
		t.Fatal(err)
	}
	// Each body sends taxes that break every rule; they are cleared, not checked.
	taxes := `"tax_regime": "HST", "subtotal": 1, "hst": 2, "gst": 3, "pst": 4`
	cases := []struct {
		name  string
		token string
		body  string
	}{
		{"Allowance", ownerToken, `{"uid": "rzr98oadsp9qc11", "date": "2025-01-10", "division": "vccd5fo56ctbigh",
			"payment_type": "Allowance", "allowance_types": ["Breakfast"], "total": 0, "description": "allowance", ` + taxes + `}`},
		{"Mileage", mileageToken, `{"uid": "u_mileage_valid", "date": "2025-01-10", "division": "vccd5fo56ctbigh",
			"payment_type": "Mileage", "distance": 100, "total": 0, "description": "mileage", ` + taxes + `}`},
		{"PersonalReimbursement", ownerToken, `{"uid": "rzr98oadsp9qc11", "date": "2025-01-10", "division": "vccd5fo56ctbigh",
			"payment_type": "PersonalReimbursement", "total": 25, "description": "personal reimbursement", ` + taxes + `}`},
	}
	for _, c := range cases {
		t.Run(c.name+" saves with no taxes", func(t *testing.T) {
			app := testutils.SetupTestApp(t)
			t.Cleanup(app.Cleanup)
			res := performTestAPIRequest(t, app, http.MethodPost, "/api/expenses", strings.NewReader(c.body),
				map[string]string{"Authorization": c.token, "Content-Type": "application/json"})
			mustStatus(t, res, http.StatusOK)
			var created struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(res.Body.Bytes(), &created); err != nil {
				t.Fatal(err)
			}
			regime, amounts := expenseTaxValues(t, app, created.ID)
			if regime != "" || amounts != [4]float64{} {
				t.Fatalf("stored %q %v; want no taxes", regime, amounts)
			}
		})
	}
}

// Section 6: vendor invoice details are optional on payment types other than
// OnAccount, and accepted when entered.
func TestVendorInvoiceDetailsOnOtherPaymentTypes(t *testing.T) {
	ownerToken, err := testutils.GenerateRecordToken("users", "time@test.com")
	if err != nil {
		t.Fatal(err)
	}
	cardFields := func(description string, invoice map[string]string) map[string]string {
		fields := taxedOnAccountFields(description, "113",
			map[string]string{"tax_regime": "HST", "subtotal": "100", "hst": "13"})
		fields["payment_type"] = "CorporateCreditCard"
		fields["cc_last_4_digits"] = "1234"
		for _, key := range []string{"vendor_invoice_number", "vendor_invoice_date", "vendor_invoice_total"} {
			delete(fields, key)
		}
		for key, value := range invoice {
			fields[key] = value
		}
		return fields
	}

	t.Run("a card expense saves without them", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		t.Cleanup(app.Cleanup)
		status, body, _ := postVendorInvoiceExpense(t, app, ownerToken, cardFields("card receipt", nil), pngContent(210))
		if status != http.StatusOK {
			t.Fatalf("create failed: %d %s", status, body)
		}
	})

	t.Run("a card expense stores them on its document", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		t.Cleanup(app.Cleanup)
		status, body, id := postVendorInvoiceExpense(t, app, ownerToken, cardFields("card invoice", map[string]string{
			"vendor_invoice_number": "CARD-77", "vendor_invoice_date": "2024-08-30", "vendor_invoice_total": "113",
		}), pngContent(211))
		if status != http.StatusOK {
			t.Fatalf("create failed: %d %s", status, body)
		}
		expense, err := app.FindRecordById("expenses", id)
		if err != nil {
			t.Fatal(err)
		}
		document, err := app.FindRecordById("expense_documents", expense.GetString("attachment_document"))
		if err != nil {
			t.Fatal(err)
		}
		if document.GetString("vendor_invoice_number") != "CARD-77" || document.GetString("vendor_invoice_number_key") != "card77" {
			t.Fatalf("document details = %q / %q; want CARD-77 / card77",
				document.GetString("vendor_invoice_number"), document.GetString("vendor_invoice_number_key"))
		}
	})

	t.Run("a card expense with part of them is refused", func(t *testing.T) {
		app := testutils.SetupTestApp(t)
		t.Cleanup(app.Cleanup)
		status, body, _ := postVendorInvoiceExpense(t, app, ownerToken, cardFields("card partial", map[string]string{
			"vendor_invoice_number": "CARD-78",
		}), pngContent(212))
		if status != http.StatusBadRequest || !strings.Contains(body, `"vendor_invoice_date":{"code":"required"`) {
			t.Fatalf("expected the date and total to be required, got %d %s", status, body)
		}
	})
}
