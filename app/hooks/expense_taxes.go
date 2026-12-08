package hooks

import (
	"net/http"

	"tybalt/errs"
	"tybalt/utilities"

	"github.com/pocketbase/pocketbase/core"
)

// The taxes of an expense: tax_regime, subtotal, hst, gst and pst. They are
// required on every save of an expense whose payment type records taxes, and
// are cleared on the others (Allowance, Mileage, PersonalReimbursement).
// Submit, approve and commit don't check them, and an expense saved before
// taxes existed keeps none until it is next saved. See section 7 of issue 153.
var expenseTaxFields = []string{"tax_regime", "subtotal", "hst", "gst", "pst"}

// validateExpenseTaxes checks an expense's taxes against its total, in whole
// cents. It runs after cleanExpense, which sets the total of the payment types
// that compute it.
func validateExpenseTaxes(expense *core.Record) error {
	if !utilities.ExpensePaymentTypeHasTaxes(expense.GetString("payment_type")) {
		expense.Set("tax_regime", "")
		for _, field := range expenseTaxFields[1:] {
			expense.Set(field, 0)
		}
		return nil
	}

	taxes := utilities.ExpenseTaxes{
		Regime:   expense.GetString("tax_regime"),
		Subtotal: utilities.CurrencyAmountToCents(expense.GetFloat("subtotal")),
		HST:      utilities.CurrencyAmountToCents(expense.GetFloat("hst")),
		GST:      utilities.CurrencyAmountToCents(expense.GetFloat("gst")),
		PST:      utilities.CurrencyAmountToCents(expense.GetFloat("pst")),
	}
	problems := utilities.CheckExpenseTaxes(taxes, utilities.CurrencyAmountToCents(expense.GetFloat("total")))
	if len(problems) == 0 {
		return nil
	}
	data := map[string]errs.CodeError{}
	for _, problem := range problems {
		if _, ok := data[problem.Field]; !ok {
			data[problem.Field] = errs.CodeError{Code: problem.Code, Message: problem.Message}
		}
	}
	return &errs.HookError{Status: http.StatusBadRequest, Message: problems[0].Message, Data: data}
}
