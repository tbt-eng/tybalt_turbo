// queue_events.go contains immediate event-driven notification queue functions.
//
// These paths build event payloads/recipients for rejection and sharing events,
// then create and send notifications immediately via shared fan-out helpers.
package notifications

import (
	"fmt"
	"strings"
	"tybalt/utilities"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase/core"
)

func formatExpenseNotificationAmount(app core.App, expense *core.Record) string {
	sourceCurrencyCode := utilities.EffectiveCurrencyCode(app, expense.GetString("currency"))
	return fmt.Sprintf("%s %.2f", sourceCurrencyCode, expense.GetFloat("total"))
}

// QueueTimesheetRejectedNotifications creates immediate notifications for a
// rejected timesheet.
//
// Recipients include the employee, rejector (if different), and the employee's
// manager (if distinct). Send errors are logged and do not fail the overall
// business operation.
func QueueTimesheetRejectedNotifications(app core.App, timesheet *core.Record, rejectorUID, reason string) error {
	employeeUID := timesheet.GetString("uid")
	weekEnding := timesheet.GetString("week_ending")

	employeeName, employeeProfile, err := getProfileDisplayName(app, employeeUID)
	if err != nil {
		app.Logger().Error(
			"error finding employee profile",
			"employee_uid", employeeUID,
			"error", err,
		)
		return fmt.Errorf("error finding employee profile: %v", err)
	}

	rejectorName, _, err := getProfileDisplayName(app, rejectorUID)
	if err != nil {
		app.Logger().Error(
			"error finding rejector profile",
			"rejector_uid", rejectorUID,
			"error", err,
		)
		return fmt.Errorf("error finding rejector profile: %v", err)
	}

	// The approver of the time sheet is told. That is the employee's manager,
	// or the manager's cover while the manager blocks submissions. A time
	// sheet with no approver falls back to the manager.
	managerUID := timesheet.GetString("approver")
	if managerUID == "" {
		managerUID = employeeProfile.GetString("manager")
	}

	data := map[string]any{
		"EmployeeName":    employeeName,
		"WeekEnding":      weekEnding,
		"RejectorName":    rejectorName,
		"RejectionReason": reason,
		"ActionURL":       BuildActionURL(app, fmt.Sprintf("/time/sheets/%s/details", timesheet.Id)),
	}

	recipients := []string{employeeUID}
	if rejectorUID != employeeUID {
		recipients = append(recipients, rejectorUID)
	}
	if managerUID != "" && managerUID != rejectorUID && managerUID != employeeUID {
		recipients = append(recipients, managerUID)
	}

	createdCount := createAndSendToRecipients(
		app,
		"timesheet_rejected",
		recipients,
		data,
		true,
		"",
		map[string]any{"timesheet_id": timesheet.Id},
	)

	app.Logger().Info(
		"created timesheet rejection notifications",
		"timesheet_id", timesheet.Id,
		"created_count", createdCount,
		"recipient_count", len(recipients),
	)

	return nil
}

// QueueExpenseRejectedNotifications creates immediate notifications for a
// rejected expense.
//
// Recipients include the employee, rejector (if different), and the employee's
// manager (if distinct). The payload includes expense date/amount and rejection
// context for template rendering.
func QueueExpenseRejectedNotifications(app core.App, expense *core.Record, rejectorUID, reason string) error {
	employeeUID := expense.GetString("uid")
	expenseDate := expense.GetString("date")
	expenseAmount := formatExpenseNotificationAmount(app, expense)

	employeeName, employeeProfile, err := getProfileDisplayName(app, employeeUID)
	if err != nil {
		app.Logger().Error(
			"error finding employee profile",
			"employee_uid", employeeUID,
			"error", err,
		)
		return fmt.Errorf("error finding employee profile: %v", err)
	}

	rejectorName, _, err := getProfileDisplayName(app, rejectorUID)
	if err != nil {
		app.Logger().Error(
			"error finding rejector profile",
			"rejector_uid", rejectorUID,
			"error", err,
		)
		return fmt.Errorf("error finding rejector profile: %v", err)
	}

	// The approver of the expense is told. That is the employee's manager,
	// or the manager's cover while the manager blocks submissions. An expense
	// with no approver falls back to the manager.
	managerUID := expense.GetString("approver")
	if managerUID == "" {
		managerUID = employeeProfile.GetString("manager")
	}

	data := map[string]any{
		"EmployeeName":    employeeName,
		"ExpenseDate":     expenseDate,
		"ExpenseAmount":   expenseAmount,
		"RejectorName":    rejectorName,
		"RejectionReason": reason,
		"ActionURL":       BuildActionURL(app, fmt.Sprintf("/expenses/%s/details", expense.Id)),
	}

	recipients := []string{employeeUID}
	if rejectorUID != employeeUID {
		recipients = append(recipients, rejectorUID)
	}
	if managerUID != "" && managerUID != rejectorUID && managerUID != employeeUID {
		recipients = append(recipients, managerUID)
	}

	createdCount := createAndSendToRecipients(
		app,
		"expense_rejected",
		recipients,
		data,
		true,
		"",
		map[string]any{"expense_id": expense.Id},
	)

	app.Logger().Info(
		"created expense rejection notifications",
		"expense_id", expense.Id,
		"created_count", createdCount,
		"recipient_count", len(recipients),
	)

	return nil
}

// QueueExpenseUncommitDecisionNotification tells the requester what became of
// their uncommit request. A direct uncommit that wrote its own row has no one
// else to tell, so a decision by the requester themself sends nothing.
func QueueExpenseUncommitDecisionNotification(app core.App, request *core.Record, reasonName string) error {
	requesterUID := request.GetString("requester")
	deciderUID := request.GetString("decided_by")
	if requesterUID == deciderUID {
		return nil
	}

	deciderName, _, err := getProfileDisplayName(app, deciderUID)
	if err != nil {
		return fmt.Errorf("error finding decider profile: %v", err)
	}

	label := []string{}
	if poNumber := request.GetString("po_number"); poNumber != "" {
		label = append(label, "PO "+poNumber)
	}
	if vendorName := request.GetString("vendor_name"); vendorName != "" {
		label = append(label, vendorName)
	}
	label = append(label, fmt.Sprintf("%s %.2f", request.GetString("currency_code"), request.GetFloat("total")))

	outcome := "The expense was uncommitted and is back in the commit queue."
	if request.GetString("outcome") == "uncommit_and_reject" {
		outcome = "The expense was uncommitted and rejected."
	}

	templateCode := "expense_uncommit_approved"
	if request.GetString("status") == "declined" {
		templateCode = "expense_uncommit_declined"
	}

	createAndSendToRecipients(
		app,
		templateCode,
		[]string{requesterUID},
		map[string]any{
			"ExpenseLabel": strings.Join(label, ", "),
			"DeciderName":  deciderName,
			"Reason":       reasonName,
			"Outcome":      outcome,
			"Comment":      request.GetString("decision_comment"),
			"ActionURL":    BuildActionURL(app, fmt.Sprintf("/expenses/%s/details", request.GetString("expense"))),
		},
		true,
		"",
		map[string]any{"request_id": request.Id},
	)
	return nil
}

// QueueTimesheetSharedNotifications creates immediate notifications for newly
// added timesheet viewers.
//
// It no-ops when no new viewers are provided and sends one notification per new
// viewer with sharer, employee, and week-ending context.
func QueueTimesheetSharedNotifications(app core.App, timesheet *core.Record, sharerUID string, newViewerUIDs []string) error {
	if len(newViewerUIDs) == 0 {
		return nil
	}

	employeeUID := timesheet.GetString("uid")
	weekEnding := timesheet.GetString("week_ending")

	sharerName, _, err := getProfileDisplayName(app, sharerUID)
	if err != nil {
		app.Logger().Error(
			"error finding sharer profile",
			"sharer_uid", sharerUID,
			"error", err,
		)
		return fmt.Errorf("error finding sharer profile: %v", err)
	}

	employeeName, _, err := getProfileDisplayName(app, employeeUID)
	if err != nil {
		app.Logger().Error(
			"error finding employee profile",
			"employee_uid", employeeUID,
			"error", err,
		)
		return fmt.Errorf("error finding employee profile: %v", err)
	}

	data := map[string]any{
		"UserName":     sharerName,
		"EmployeeName": employeeName,
		"WeekEnding":   weekEnding,
		"ActionURL":    BuildActionURL(app, fmt.Sprintf("/time/sheets/%s/details", timesheet.Id)),
	}

	createdCount := createAndSendToRecipients(
		app,
		"timesheet_shared",
		newViewerUIDs,
		data,
		true,
		"",
		map[string]any{"timesheet_id": timesheet.Id},
	)

	app.Logger().Info(
		"created timesheet shared notifications",
		"timesheet_id", timesheet.Id,
		"created_count", createdCount,
	)

	return nil
}

// absorbProposalCollectionLabels name each collection whose absorb can be
// proposed, as notifications show it.
var absorbProposalCollectionLabels = map[string]string{
	"clients":         "Client",
	"client_contacts": "Contact",
	"vendors":         "Vendor",
}

// QueueAbsorbProposalOutcomeNotification tells the requester that their
// absorb proposal was carried out (accepted, once the absorb is committed),
// declined or overtaken by another absorb (obsolete). A decision by the
// requester themself sends nothing.
func QueueAbsorbProposalOutcomeNotification(app core.App, proposal *core.Record) error {
	requesterUID := proposal.GetString("requester")
	deciderUID := proposal.GetString("decided_by")
	if requesterUID == deciderUID {
		return nil
	}

	templateCode := ""
	switch proposal.GetString("status") {
	case "accepted":
		templateCode = "absorb_proposal_accepted"
	case "declined":
		templateCode = "absorb_proposal_declined"
	case "obsolete":
		templateCode = "absorb_proposal_obsolete"
	default:
		return nil
	}

	deciderName := ""
	if deciderUID != "" {
		name, _, err := getProfileDisplayName(app, deciderUID)
		if err != nil {
			return fmt.Errorf("error finding decider profile: %v", err)
		}
		deciderName = name
	}

	targetLabel := absorbProposalCollectionLabels[proposal.GetString("collection_name")] + " " + proposal.GetString("target_name")
	if clientName := proposal.GetString("client_name"); clientName != "" {
		targetLabel += " of " + clientName
	}

	rows, err := app.FindAllRecords("absorb_proposal_records", dbx.HashExp{"proposal": proposal.Id})
	if err != nil {
		return fmt.Errorf("error finding absorb proposal records: %v", err)
	}
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.GetString("record_name"))
	}

	createAndSendToRecipients(
		app,
		templateCode,
		[]string{requesterUID},
		map[string]any{
			"TargetLabel": targetLabel,
			"Records":     strings.Join(names, ", "),
			"DeciderName": deciderName,
			"Comment":     proposal.GetString("decision_comment"),
			"ActionURL":   BuildActionURL(app, "/absorb/proposals?status=decided"),
		},
		true,
		"",
		map[string]any{"absorb_proposal_id": proposal.Id},
	)
	return nil
}

// QueueCoverUnavailableNotifications tells HR and a blocked manager
// that the manager's cover can no longer approve, so Turbo refuses
// the submissions of the manager's staff. Recipients are the manager and every
// active hr claim holder. HR gets a link to the manager's admin profile, where
// HR chooses a new cover; the manager gets a link to their profile.
//
// The caller sends this once per problem (utilities.ClaimBlockNotice). It
// returns how many notifications it created, so the caller can send again
// later when none went out.
func QueueCoverUnavailableNotifications(app core.App, managerUID string, coverUID string, problem string) (int, error) {
	managerName, _, err := getProfileDisplayName(app, managerUID)
	if err != nil {
		return 0, fmt.Errorf("error finding blocked manager profile: %v", err)
	}
	coverName := utilities.UserDisplayName(app, coverUID)
	if coverName == "" {
		coverName = "No one"
	}

	hrRows := []struct {
		UID string `db:"uid"`
	}{}
	if err := app.DB().NewQuery(`
		SELECT DISTINCT uc.uid AS uid
		FROM user_claims uc
		JOIN claims c ON c.id = uc.cid
		JOIN admin_profiles ap ON ap.uid = uc.uid
		WHERE c.name = 'hr' AND ap.active = 1
		ORDER BY uc.uid
	`).All(&hrRows); err != nil {
		return 0, fmt.Errorf("error finding hr claim holders: %v", err)
	}
	hrRecipients := []string{}
	for _, row := range hrRows {
		if row.UID != managerUID {
			hrRecipients = append(hrRecipients, row.UID)
		}
	}

	data := func(actionPath string) map[string]any {
		return map[string]any{
			"ManagerName": managerName,
			"CoverName":   coverName,
			"Reason":      utilities.CoverProblemText(problem),
			"ActionURL":   BuildActionURL(app, actionPath),
		}
	}
	logContext := map[string]any{"manager_uid": managerUID, "problem": problem}

	adminProfilePath := "/admin_profiles/list"
	if adminProfile, err := app.FindFirstRecordByData("admin_profiles", "uid", managerUID); err == nil {
		adminProfilePath = fmt.Sprintf("/admin_profiles/%s/details", adminProfile.Id)
	}
	created := createAndSendToRecipients(app, "submission_cover_unavailable", hrRecipients, data(adminProfilePath), true, "", logContext)
	created += createAndSendToRecipients(app, "submission_cover_unavailable", []string{managerUID}, data("/profile/"+managerUID), true, "", logContext)

	app.Logger().Info(
		"created cover unavailable notifications",
		"manager_uid", managerUID,
		"created_count", created,
	)
	return created, nil
}
