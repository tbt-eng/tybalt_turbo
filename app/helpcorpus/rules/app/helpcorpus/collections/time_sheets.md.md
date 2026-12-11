<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/helpcorpus/collections/time_sheets.md","sha256":"5b95acbf110e333d030a04ab0302f6973ae2bfd723250d645a5442f48175e10b","model":"claude-sonnet-5-5"} -->

# Rules in app/helpcorpus/collections/time_sheets.md

## Who can list and view time sheets

Lines 9-25

Asked as: who can see my timesheet; view someone else's time sheet; approver cannot see time sheet; reviewer access to timesheet

The same filter governs listing and viewing a time sheet. The person whose time sheet it is always passes. Once the time sheet is submitted, its approver (approver) passes, and so does anyone listed as a reviewer of it (time_sheet_reviewers). A committer (the commit claim) passes when the time sheet is submitted and has an approved date. A person with the report claim passes when the time sheet has a committed date.

## Time sheets cannot be created through the API

Lines 27-29

Asked as: create timesheet via API; API creating time sheet fails; add time sheet programmatically; new timesheet forbidden

Nobody can create a time sheet through the API, except a PocketBase superuser. Turbo's own server code can still create one.

## Time sheets cannot be updated through the API

Lines 31-33

Asked as: edit timesheet through API; API update time sheet denied; change timesheet hours via API; timesheet update forbidden

Nobody can update a time sheet through the API, except a PocketBase superuser. Turbo's own server code can still change one.

## Time sheets cannot be deleted through the API

Lines 35-37

Asked as: delete timesheet API; remove time sheet via API; API cannot delete timesheet; erase timesheet record

Nobody can delete a time sheet through the API, except a PocketBase superuser. Turbo's own server code can still delete one.

## Work week hours must be from 8 to 40

Lines 45-45

Asked as: hours too few timesheet; work week hours out of range; timesheet hours over 40; how many hours per week

A time sheet must have work week hours (work_week_hours) of at least 8 and at most 40.

## Week ending date format and payroll ID pattern

Lines 47-56

Asked as: wrong date format week ending; payroll number rejected; payroll ID invalid; CMS payroll code error

The week ending (week_ending) must look like YYYY-MM-DD. The payroll ID (payroll_id) is required. It must be a number that does not start with 0, or CMS followed by 1 or 2 digits.

## One time sheet per person per week

Lines 66-66

Asked as: duplicate timesheet same week; two timesheets one week; timesheet already exists for week; same week submitted twice

A unique index stops two time sheets from having the same person (uid) and week ending (week_ending).
