package routes

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"tybalt/utilities"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

func createBundleTimesheetHandler(app core.App) func(e *core.RequestEvent) error {
	return func(e *core.RequestEvent) error {
		if err := requireTimeEditing(app); err != nil {
			return err
		}
		if err := requireTimeClaim(app, e.Auth); err != nil {
			return err
		}

		// Validate the date
		weekEndingTime, err := time.Parse("2006-01-02", e.Request.PathValue("weekEnding"))
		if err != nil {
			return e.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid date format. Use YYYY-MM-DD"})
		}

		// validate weekEndingTime is a Saturday
		if weekEndingTime.Weekday() != time.Saturday {
			return e.JSON(http.StatusBadRequest, map[string]string{"error": "Week ending date must be a Saturday"})
		}

		// Store the week ending date string
		weekEnding := weekEndingTime.Format("2006-01-02")

		// get the auth record from the context
		authRecord := e.Auth
		userId := authRecord.Id

		/*
			This function will throw an error if a time_sheets record already
			exists for the specified uid and week_ending. If a timesheet does not
			exist, it will validate information across all of the user's time
			entries records for the week ending date. If the information is valid,
			it will then create a new time_sheets record for the user with the
			given week ending date then write the timesheet id to every time
			entries record that has the same user id and week ending date.
		*/

		// transactionError is used to store any error that occurs during the
		// transaction. If no error occurs, it will be nil.
		var transactionError error
		var httpResponseStatusCode int
		// routing is where the new time sheet went. refused is set when the
		// manager's block refused it.
		var routing utilities.SubmissionRoute
		var refused *utilities.SubmissionRefusal

		// Start a transaction
		err = app.RunInTransaction(func(txApp core.App) error {

			// Check if a time sheet already exists. This is also prevented by the
			// unique index on the time_sheets table so may not be necessary, but
			// it does send a more user-friendly error message.
			existingTimeSheet, err := txApp.FindFirstRecordByFilter("time_sheets", "uid={:userId} && week_ending={:weekEnding}", dbx.Params{
				"userId":     userId,
				"weekEnding": weekEnding,
			})
			if err == nil && existingTimeSheet != nil {
				return fmt.Errorf("a time sheet already exists for this user and week ending date")
			}

			// Get the candidate time entries
			timeEntries, err := txApp.FindRecordsByFilter("time_entries", "uid={:userId} && week_ending={:weekEnding}", "", 0, 0, dbx.Params{
				"userId":     userId,
				"weekEnding": weekEnding,
			})
			if err != nil {
				return fmt.Errorf("error fetching time entries: %v", err)
			}

			// Load the user's admin_profile record to get values for the new
			// time_sheets record
			admin_profile, err := txApp.FindFirstRecordByFilter("admin_profiles", "uid={:userId}", dbx.Params{
				"userId": userId,
			})
			if err != nil {
				return fmt.Errorf("error fetching user's admin profile: %v", err)
			}

			// Load the payroll year end date that opens the time-off period this
			// time sheet falls in. validateTimeEntries compares it with the
			// opening_date in the admin_profile, and only when PPTO or Vacation is
			// claimed on this time sheet.
			payrollYearEndDateAsTime, err := payrollYearEndDateBefore(txApp, weekEnding)
			if err != nil {
				return err
			}

			// Validate the time entries as a group
			if err := validateTimeEntries(txApp, admin_profile, payrollYearEndDateAsTime, timeEntries); err != nil {
				transactionError = err
				httpResponseStatusCode = http.StatusUnprocessableEntity
				return err
			}

			// Get the collection for time_sheets
			time_sheets_collection, err := app.FindCollectionByNameOrId("time_sheets")
			if err != nil {
				return fmt.Errorf("error fetching time_sheets collection: %v", err)
			}

			// Get the manager (approver) from the profiles collection
			profile, err := txApp.FindFirstRecordByFilter("profiles", "uid = {:userId}", dbx.Params{
				"userId": userId,
			})
			if err != nil {
				return fmt.Errorf("error fetching user profile: %v", err)
			}

			// manager is mandatory on the profiles collection in pocketbase
			// rules so there is no need to check if it exists.
			managerUID := profile.GetString("manager")

			// A manager with the submission block on sends the time sheet to
			// their cover, or refuses it when that person can't
			// approve (utilities.RouteSubmission).
			route, routeErr := utilities.RouteSubmission(txApp, userId, managerUID)
			var refusal *utilities.SubmissionRefusal
			if errors.As(routeErr, &refusal) {
				refused = refusal
				transactionError = &CodeError{Code: utilities.SubmissionRefusedCode, Message: refusal.Error()}
				httpResponseStatusCode = http.StatusBadRequest
				return transactionError
			}
			if routeErr != nil {
				return fmt.Errorf("error routing the time sheet: %v", routeErr)
			}
			routing = route

			// A redirected time sheet goes to a cover that
			// RouteSubmission checked. Otherwise verify that the manager is
			// active and has the `tapr` claim (server-side enforcement mirrors
			// UI).
			if !route.Redirected {
				active, activeErr := utilities.IsUserActive(txApp, managerUID)
				if activeErr != nil {
					return fmt.Errorf("error checking manager active status: %v", activeErr)
				}
				if !active {
					transactionError = &CodeError{
						Code:    "approver_not_active",
						Message: "the approver (your manager) is not an active user",
					}
					httpResponseStatusCode = http.StatusBadRequest
					return transactionError
				}

				hasTapr, claimErr := utilities.HasClaimByUserID(txApp, managerUID, "tapr")
				if claimErr != nil {
					return fmt.Errorf("error checking manager tapr claim: %v", claimErr)
				}
				if !hasTapr {
					transactionError = &CodeError{
						Code:    "unqualified_approver",
						Message: "the approver must have the tapr claim",
					}
					httpResponseStatusCode = http.StatusBadRequest
					return transactionError
				}
			}

			approverUID := route.Approver

			// Create new time sheet
			newTimeSheet := core.NewRecord(time_sheets_collection)
			newTimeSheet.Set("uid", userId)
			newTimeSheet.Set("week_ending", weekEnding)
			newTimeSheet.Set("approver", approverUID)
			newTimeSheet.Set("reassigned_from", route.ReassignedFrom)
			newTimeSheet.Set("submitted", true)

			// If the user is their own manager (and thus the approver), auto-approve
			// the timesheet at bundle time. The tapr-claim check above already
			// guarantees that a self-approver holds the tapr claim.
			if approverUID == userId {
				newTimeSheet.Set("approved", time.Now())
			}

			// set values in the new time sheet
			newTimeSheet.Set("work_week_hours", admin_profile.Get("work_week_hours"))
			newTimeSheet.Set("salary", admin_profile.Get("salary"))
			newTimeSheet.Set("payroll_id", admin_profile.Get("payroll_id"))

			if err := txApp.Save(newTimeSheet); err != nil {
				return fmt.Errorf("error creating new time sheet: %v", err)
			}

			// if the admin_profile.skip_min_time_check is set to "on_next_bundle",
			// then we need to change it to "no" and save the record
			if admin_profile.Get("skip_min_time_check") == "on_next_bundle" {
				admin_profile.Set("skip_min_time_check", "no")
				if err := txApp.Save(admin_profile); err != nil {
					return fmt.Errorf("error updating admin profile: %v", err)
				}
			}

			// Update time entries with new time sheet ID
			for _, entry := range timeEntries {
				entry.Set("tsid", newTimeSheet.Id)
				if err := txApp.Save(entry); err != nil {
					return fmt.Errorf("error updating time entry: %v", err)
				}
			}

			return nil // Return nil if transaction is successful
		})

		if err != nil {
			if refused != nil {
				notifySubmissionRefused(app, refused)
			}
			// Check if the error is a CodeError and return the appropriate JSON response
			if codeError, ok := transactionError.(*CodeError); ok {
				body := map[string]interface{}{
					"message": codeError.Message,
					"code":    codeError.Code,
				}
				return e.JSON(httpResponseStatusCode, body)
			}
			return e.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}

		response := submissionRouteResponse(app, routing)
		response["message"] = "Time sheet processed successfully"
		return e.JSON(http.StatusOK, response)
	}
}

// payrollYearEndDateBefore returns the most recent payroll_year_end_dates date
// that is before weekEnding (a "2006-01-02" string).
//
// The payroll_year_end_dates collection stores the dates after which the PPTO
// and Vacation balances are reset each year. Each is the last Saturday of its
// payroll year, so a time sheet whose week ends on that Saturday still belongs
// to the year that is ending. That is why the comparison is strict: with "<="
// the last week of the year was treated as the first week of the next one, and
// time off on it was refused until the new opening balances were set.
//
// The date returned must not be after the opening_date in the admin_profile.
// If it is, the opening balances are out of date and a time sheet that claims
// PPTO or Vacation cannot be submitted until accounting updates them. This
// stops a user from claiming expired time off from a previous year on a time
// sheet in the following year.
func payrollYearEndDateBefore(app core.App, weekEnding string) (time.Time, error) {
	records, err := app.FindRecordsByFilter("payroll_year_end_dates", "date < {:weekEnding}", "-date", 1, 0, dbx.Params{
		"weekEnding": weekEnding,
	})
	if err != nil {
		return time.Time{}, fmt.Errorf("error fetching time off reset dates")
	}
	if len(records) == 0 {
		return time.Time{}, fmt.Errorf("no payroll year end dates found for the week ending %v", weekEnding)
	}
	payrollYearEndDate := records[0].GetString("date")
	payrollYearEndDateAsTime, err := time.Parse("2006-01-02", payrollYearEndDate)
	if err != nil {
		return time.Time{}, fmt.Errorf("error parsing time off reset date: %v", err)
	}

	// verify that the payroll year end date is a Saturday
	if payrollYearEndDateAsTime.Weekday() != time.Saturday {
		return time.Time{}, fmt.Errorf("payroll year end date %s is not a Saturday, contact support", payrollYearEndDate)
	}
	return payrollYearEndDateAsTime, nil
}
