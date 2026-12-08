package utilities

import "fmt"

// The taxes of an expense, in whole cents. The expense editor does the same
// arithmetic in ui/src/lib/expenseTaxes.ts; keep the two in step. See section
// 7 of issue 153.

// The values of expenses.tax_regime. Empty means no taxes are recorded.
const (
	TaxRegimeHST      = "HST"
	TaxRegimeGSTPST   = "GST_PST"
	TaxRegimeNoCADTax = "NO_CAD_TAX"
)

// ExpensePaymentTypeHasTaxes reports whether an expense of this payment type
// records taxes. Allowance, Mileage and PersonalReimbursement don't.
func ExpensePaymentTypeHasTaxes(paymentType string) bool {
	switch paymentType {
	case "Allowance", "Mileage", "PersonalReimbursement":
		return false
	}
	return true
}

// IncludedTaxCents returns the tax in a tax-included amount at the rate
// numerator/denominator of the amount (13/113 for 13% HST, 5/105 for 5% GST),
// rounded to the nearest cent with half a cent rounded up. amountCents must
// not be negative.
func IncludedTaxCents(amountCents, numerator, denominator int64) int64 {
	if amountCents <= 0 {
		return 0
	}
	return (2*amountCents*numerator + denominator) / (2 * denominator)
}

// DefaultHSTCents is the Ontario HST in a total: total × 13 / 113.
func DefaultHSTCents(totalCents int64) int64 {
	return IncludedTaxCents(totalCents, 13, 113)
}

// DefaultGSTCents is the GST in what remains of a total once the PST is taken
// off: (total − PST) × 5 / 105. GST is charged on the price without PST.
func DefaultGSTCents(totalCents, pstCents int64) int64 {
	return IncludedTaxCents(totalCents-pstCents, 5, 105)
}

// ExpenseTaxes holds an expense's taxes in whole cents.
type ExpenseTaxes struct {
	Regime   string
	Subtotal int64
	HST      int64
	GST      int64
	PST      int64
}

// ExpenseTaxProblem is one broken rule, keyed by the field to show it on.
type ExpenseTaxProblem struct {
	Field   string
	Code    string
	Message string
}

func formatCents(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}

// CheckExpenseTaxes returns the rules that taxes break against a total, in a
// fixed order, or nil when they keep them all:
//
//	HST:        GST and PST are 0, and subtotal + HST = total
//	GST_PST:    HST is 0, and subtotal + GST + PST = total
//	NO_CAD_TAX: HST, GST and PST are 0, and subtotal = total
//
// No amount may be negative.
func CheckExpenseTaxes(taxes ExpenseTaxes, totalCents int64) []ExpenseTaxProblem {
	var problems []ExpenseTaxProblem
	add := func(field, code, message string) {
		problems = append(problems, ExpenseTaxProblem{Field: field, Code: code, Message: message})
	}

	var zero []string
	switch taxes.Regime {
	case TaxRegimeHST:
		zero = []string{"gst", "pst"}
	case TaxRegimeGSTPST:
		zero = []string{"hst"}
	case TaxRegimeNoCADTax:
		zero = []string{"hst", "gst", "pst"}
	case "":
		add("tax_regime", "required", "Select the tax regime.")
		return problems
	default:
		add("tax_regime", "invalid", "Select HST, GST/PST or no Canadian tax.")
		return problems
	}

	amounts := map[string]int64{"subtotal": taxes.Subtotal, "hst": taxes.HST, "gst": taxes.GST, "pst": taxes.PST}
	labels := map[string]string{"subtotal": "The subtotal", "hst": "HST", "gst": "GST/TPS", "pst": "PST (TVQ/QST)"}
	for _, field := range []string{"subtotal", "hst", "gst", "pst"} {
		if amounts[field] < 0 {
			add(field, "negative", labels[field]+" cannot be negative.")
		}
	}
	for _, field := range zero {
		if amounts[field] != 0 {
			add(field, "not_in_regime", labels[field]+" must be 0 with this tax regime.")
		}
	}
	if len(problems) > 0 {
		return problems
	}

	sum := taxes.Subtotal + taxes.HST + taxes.GST + taxes.PST
	if sum != totalCents {
		direction := "more"
		difference := sum - totalCents
		if difference < 0 {
			direction = "less"
			difference = -difference
		}
		add("subtotal", "taxes_do_not_add_up", fmt.Sprintf(
			"The subtotal and taxes add up to %s, %s %s than the total of %s.",
			formatCents(sum), formatCents(difference), direction, formatCents(totalCents)))
	}
	return problems
}
