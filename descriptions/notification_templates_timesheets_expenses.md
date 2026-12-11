### Notification Templates for Timesheets and Expenses

Notification templates for the notifications described in [Issue #86](https://github.com/tbt-eng/tybalt_turbo/issues/86). All six are built: `app/notifications/queue_reminders.go` queues the three reminders from cron jobs, and `app/notifications/queue_events.go` sends the other three when the event happens. Turbo sends a template only while its code is `true` in the `notifications` row of `app_config`.

Each link is the `{{.ActionURL}}` placeholder. The code fills it with the app URL and the path of the page: `/time/entries/list`, `/expenses/pending`, `/time/sheets/pending`, `/time/sheets/<id>/details` or `/expenses/<id>/details`. Turbo refuses to send an email whose text still has the old `{APP_URL}` or `{:RECORD_ID}` placeholder.

---

### `timesheet_submission_reminder`

- **Code**: `timesheet_submission_reminder`
- **Description**: Sent to users who have not submitted their timesheet for the previous week. Only users whose admin profile has `time_sheet_expected` set get it.
- **Subject**: `Please submit a timesheet for last week`
- **Text email**:

```text
Hello {{.RecipientName}},

You have not submitted your timesheet for the week ending {{.WeekEnding}}.

Please review your time entries then submit here:

{{.ActionURL}}
```

---

### `expense_approval_reminder`

- **Code**: `expense_approval_reminder`
- **Description**: Sent to managers with one or more expenses awaiting their approval.
- **Subject**: `Expenses await your approval`
- **Text email**:

```text
Hello {{.RecipientName}},

One or more expenses are awaiting your approval.

Please review and approve or reject them here:

{{.ActionURL}}
```

---

### `timesheet_approval_reminder`

- **Code**: `timesheet_approval_reminder`
- **Description**: Sent to managers with one or more timesheets awaiting their approval.
- **Subject**: `Time sheets await your approval`
- **Text email**:

```text
Hello {{.RecipientName}},

One or more timesheets are awaiting your approval.

Please review and approve or reject them here:

{{.ActionURL}}
```

---

### `timesheet_rejected`

- **Code**: `timesheet_rejected`
- **Description**: Sent when a timesheet is rejected to the employee, the rejector, and the approver recorded on the timesheet (if different from the rejector). The approver is the employee's manager, or the manager's cover while the manager blocks submissions (see `submission_block.md`). A timesheet with no approver falls back to the manager on the employee's profile. The description stored with the template still says "the employee's manager".
- **Subject**: `A time sheet was rejected`
- **Text email**:

```text
Hello {{.RecipientName}},

The timesheet for {{.EmployeeName}} for the week ending {{.WeekEnding}} was rejected by {{.RejectorName}} for the following reason:

{{.RejectionReason}}

You can review the timesheet and make any required changes here:

{{.ActionURL}}
```

---

### `expense_rejected`

- **Code**: `expense_rejected`
- **Description**: Sent when an expense is rejected to the employee, the rejector, and the approver recorded on the expense (if different from the rejector). The approver is the employee's manager, or the manager's cover while the manager blocks submissions (see `submission_block.md`). An expense with no approver falls back to the manager on the employee's profile. The description stored with the template still says "the employee's manager".
- **Subject**: `An expense was rejected`
- **Text email**:

```text
Hello {{.RecipientName}},

The expense submitted by {{.EmployeeName}} on {{.ExpenseDate}} for {{.ExpenseAmount}} was rejected by {{.RejectorName}} for the following reason:

{{.RejectionReason}}

You can review the expense and make any required changes here:

{{.ActionURL}}
```

---

### `timesheet_shared`

- **Code**: `timesheet_shared`
- **Description**: Sent to newly added viewers when a timesheet is shared with them for review.
- **Subject**: `A time sheet has been shared with you`
- **Text email**:

```text
Hello {{.RecipientName}},

{{.UserName}} has shared a timesheet for {{.EmployeeName}} for the week ending {{.WeekEnding}} with you for review.

You can view the shared timesheet here:

{{.ActionURL}}
```

---

### `submission_cover_unavailable`

This one is not from Issue #86. It belongs to the submission block (`submission_block.md`); migration `1796944024_submission_block.go` adds it and turns it on.

- **Code**: `submission_cover_unavailable`
- **Description**: Tells HR and a blocked manager that the person covering for the manager can no longer approve. Sent to every active holder of the `hr` claim and to the blocked manager, once for each problem. HR's link opens the manager's admin profile; the manager's link opens their own profile.
- **Subject**: `{{.ManagerName}}'s staff can't submit time sheets or expenses`
- **Text email**:

```text
Hello {{.RecipientName}},

{{.ManagerName}} isn't accepting submissions. {{.CoverName}} covers for {{.ManagerName}}, but can't approve now: {{.Reason}}.

Until someone chooses a new person to cover, {{.ManagerName}}'s staff can't submit time sheets or expenses. Turbo refuses them and tells the staff to contact HR.

{{.ActionURL}}
```
