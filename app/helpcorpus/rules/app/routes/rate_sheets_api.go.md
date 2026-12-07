<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/rate_sheets_api.go","sha256":"cbedf9c125888262426883d21ed44ab9b115f8ea162c5c38829535ec6324b1cd","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/rate_sheets_api.go

## Only job-claim holders can activate a rate sheet

Lines 29-36

Asked as: can't activate rate sheet; no permission to activate; activate button not working; who can turn on rates

Turbo refuses to activate a rate sheet unless the person has the job claim (procurement). The message is "you do not have permission to activate rate sheets".

## Activating a rate sheet that is a request's proposed rates

Lines 44-47

Asked as: activate proposed rates; request rates won't activate; draft rates activation; turn on request rates

Turbo refuses to activate a rate sheet that holds the proposed rates of a project request (a draft). The proposed rates are activated when the job is created.

## Activating an already active rate sheet

Lines 49-56

Asked as: already active rate sheet; activate does nothing; sheet already on; rate sheet already live

When the rate sheet is already active, activation changes nothing. Turbo answers 'rate sheet is already active'.

## Cannot activate an older revision of a rate sheet

Lines 58-67

Asked as: old revision won't activate; activate older version; newer version exists; activate previous revision

Turbo refuses to activate a rate sheet when a newer revision with the same code exists. The message is 'cannot activate - a newer revision exists'.

## Activation needs an entry for every role

Lines 69-78

Asked as: rate sheet incomplete; missing role rates; role missing from sheet; can't activate missing roles

Turbo refuses to activate a rate sheet that lacks an entry for some role. The message is 'rate sheet is incomplete - missing entries for some roles' and it lists the missing roles.

## Activation checks for duplicates and deactivates other revisions

Lines 80-98

Asked as: duplicate sheet on activate; activation replaces other revisions; activate old revisions switched off; activation error duplicate

Activation runs in one transaction. It checks for an identical active sheet, deactivates the other revisions and activates this one (hooks.ActivateRateSheet). If a duplicate is found, Turbo returns that error instead of activating.

## Deactivation blocked by waiting project requests

Lines 102-193

Asked as: can't deactivate rate sheet; waiting project request blocks; deactivate stuck approval; sheet used by pending request

Turbo refuses to deactivate a rate sheet that a project request in Awaiting approval or Awaiting creation uses. The message is 'A project request that uses this rate sheet is waiting for approval or job creation, so the sheet can't be deactivated.' With several requests it says '<n> project requests that use this rate sheet are waiting...'. Draft, Recalled and Rejected requests do not block, because they are checked again at submission.

## Only job-claim holders can deactivate a rate sheet

Lines 161-168

Asked as: no permission to deactivate; can't turn off rate sheet; who can deactivate rates; deactivate button greyed

Turbo refuses deactivation unless the person holds the job claim. The message is 'you do not have permission to deactivate rate sheets'.

## Deactivating an inactive rate sheet

Lines 174-210

Asked as: already inactive sheet; deactivate does nothing; sheet already off; rate sheet already disabled

When the rate sheet is already inactive, Turbo changes nothing and answers 'rate sheet is already inactive'. The waiting-request check does not run. A successful deactivation answers 'rate sheet deactivated'.

## Cannot delete an active rate sheet

Lines 231-234

Asked as: can't delete live sheet; delete active rate sheet; remove active rates; deleting active sheet fails

Turbo refuses to delete an active rate sheet. The message is 'Deactivate the rate sheet before you delete it.'

## Cannot delete a project request's proposed rates

Lines 235-239

Asked as: delete request rates; remove proposed rates; can't delete draft rates; delete rates of request

Turbo refuses to delete a rate sheet that holds a project request's proposed rates. The message is 'This rate sheet holds the proposed rates of a project request. Delete the request to delete it.'

## Rate sheet delete blocked when a job uses or used it

Lines 242-266

Asked as: delete sheet used by job; job used this rate sheet; can't remove rates used by job; past job rate sheet delete

Turbo refuses to delete a rate sheet that a job uses now or used in any past rate sheet period. The message is 'A job uses or has used this rate sheet, so it can't be deleted.'

## Rate sheet delete blocked by pending absorb

Lines 257-281

Asked as: delete blocked by absorb; absorb waiting to commit; rate sheet absorb pending; can't delete any sheet

Turbo refuses to delete any rate sheet while a rate sheet absorb waits to be committed or undone. This applies to every sheet, not only those in the absorb. The message is 'A rate sheet absorb is waiting to be committed or undone. Finish it before you delete a rate sheet.'

## Rate sheet delete blocked by project request, based-on, or history

Lines 267-278

Asked as: delete blocked by request history; sheet has former names; former codes stop delete; based on request delete error

Turbo refuses to delete a rate sheet in these cases, each with its own message: a project request uses it; the rates of a project request started from it ('based on'); it has former names; it has former codes. The checks run in that order and the first match is reported.

## What deleting a rate sheet removes

Lines 286-323

Asked as: what happens when rate sheet deleted; does deleting remove entries; code reuse after delete; deleted sheet code again

Deleting a rate sheet also deletes its entries. Any revision may be deleted. The code stays reserved and Turbo never issues it again.

## Only admins can delete a rate sheet

Lines 295-311

Asked as: who can delete rate sheet; delete needs admin; no permission to delete rates; rate sheet not found

Turbo refuses to delete a rate sheet unless the person holds the admin claim. The message is 'you do not have permission to delete rate sheets'. A missing sheet gives 'Rate sheet not found.'

## Entry update needs a rate or overtime rate

Lines 327-358

Asked as: entry update empty; save entry without rate; rate or overtime missing; only rate and overtime change

Turbo refuses an entry update that sends neither rate nor overtime_rate. The message is 'at least one of rate or overtime_rate must be provided'. Only those two fields can change.

## Only admins can update a rate sheet entry

Lines 340-347

Asked as: can't edit rate entry; who can change rates; no permission to edit entries; update rate entry denied

Turbo refuses to update a rate sheet entry unless the person holds the admin claim. The message is 'you do not have permission to update rate sheet entries'.

## Entry rate must be a whole number of at least 1

Lines 367-376

Asked as: rate decimal not allowed; rate zero error; rate must be whole; fractional rate refused

When updating an entry, Turbo refuses a rate below 1 with 'rate must be at least 1'. It refuses a fractional rate with 'rate must be a whole number'.

## Entry overtime rate limits

Lines 377-385

Asked as: overtime rate too low; overtime decimals error; overtime rate zero; overtime two decimals limit

When updating an entry, Turbo refuses an overtime rate below 1 with 'overtime_rate must be at least 1'. It also refuses more than two decimal places, with the overtime rate decimals message.

## Entry change cannot duplicate another active sheet

Lines 387-420

Asked as: same rates as another sheet; duplicate rates on edit; entry change matches active sheet; rates identical to other sheet

When an entry belongs to an active sheet, Turbo refuses a change that makes the sheet's rates identical to another active sheet's. Other revisions of the same code are not compared. An inactive sheet is not checked here, because activation checks it.

## Entry of a proposed-rates sheet cannot be edited

Lines 395-398

Asked as: can't edit request rates; change proposed rates; edit rates of request; request rate entry locked

Turbo refuses to change an entry of a rate sheet that holds a project request's proposed rates. The requester changes them through the request.

## Saving an entry change on an inactive sheet skips the duplicate check

Lines 421-421

Asked as: inactive sheet duplicate check; edit inactive sheet rates; entry saved without check; duplicate check on inactive

When an admin updates a rate sheet entry on an active sheet, Turbo saves the change only after the duplicate check passes. When the sheet is inactive, Turbo saves the entry with no duplicate check. Activation checks an inactive sheet later.

## Entry rate and overtime rate update response

Lines 431-436

Asked as: entry updated reply; rate saved message; confirmation after rate change; what does update return

After a successful entry update, Turbo replies 'rate sheet entry updated'. The reply shows the saved rate and overtime rate.

## Rate sheet validation errors name each field

Lines 472-479

Asked as: validation error rate sheet; which field is wrong; entries error position; rate sheet error details

When a rate sheet request has invalid fields, Turbo refuses it with 'Validation error'. It reports the first error of each field. An entry's error is keyed by its position, such as entries.0.rate.

## Rate sheet entry validation on create

Lines 523-552

Asked as: new sheet needs entry; duplicate role on create; rate sheet entry rules; role required when creating

A new rate sheet needs at least one entry ('at least one entry is required'). Each entry needs a role ('entry role is required') and each role may appear once ('entry role must be unique'). The rate must be a whole number of at least 1. The overtime rate must be at least 1 with at most two decimal places.

## Rate sheet entry rules on create, in detail

Lines 527-552

Asked as: create sheet rules; entry rate minimum on create; whole number rate create; overtime rule for new sheet

A new sheet or revision needs at least one entry ('at least one entry is required'). Each entry needs a role ('entry role is required'). A role may appear once ('entry role must be unique'). The rate must be at least 1 ('entry rate must be at least 1') and a whole number ('entry rate must be a whole number'). The overtime rate must be at least 1 and have at most two decimal places.

## Creating a new rate sheet needs the job claim

Lines 569-578

Asked as: can't create rate sheet; no permission to create rates; copy rate sheet denied; new rate sheet access

A new rate sheet or a copy (revision 0) needs the job claim. The message is 'you do not have permission to create rate sheets'.

## Revising a rate sheet needs revise or admin claim

Lines 579-591

Asked as: can't revise rate sheet; no permission to revise; revision permission missing; who can make revision

A revision (revision above 0) needs the rate_sheet_revise claim or the admin claim. The message is 'you do not have permission to revise rate sheets'.

## Rate sheet effective date rules

Lines 600-609

Asked as: effective date error; date format rate sheet; effective date required; invalid effective date

A rate sheet needs an effective date. The message is 'effective date is required' when it is empty and 'effective date must be in YYYY-MM-DD format' when the format is wrong. Turbo also refuses a date that is not a real date. Spaces around it are trimmed.

## Rate sheet revision cannot be negative

Lines 611-614

Asked as: negative revision number; revision below zero; revision number error; minus revision refused

Turbo refuses a rate sheet with a negative revision. The message is 'revision must be 0 or greater'.

## New rate sheet cannot send a code

Lines 622-628

Asked as: code on new sheet; sending code when creating; new sheet code error; code given at creation

A new rate sheet (revision 0) may not send a code. Turbo refuses with 'a new rate sheet gets its code when it is saved'.

## Revision must find the sheet it revises

Lines 629-651

Asked as: no sheet to revise; revise not found; revision can't find sheet; which sheet does revision use

A revision finds its sheet by code. When no code is sent, it finds it by name. If none is found, Turbo refuses with 'there is no rate sheet to revise'. The revision takes the sheet's code, and keeps the sheet's name when it sends none.

## Cannot revise a project request's proposed rates

Lines 641-645

Asked as: revise request rates; revise proposed rates; request rates no revisions; can't make revision of request

Turbo refuses to revise a rate sheet that holds a project request's proposed rates. They have no revisions until the job is created.

## Revision effective date cannot be before previous revision

Lines 653-664

Asked as: effective date before previous; revision date too early; date earlier than last revision; previous revision date error

A revision's effective date may equal but not precede the previous revision's date. Otherwise Turbo refuses with 'effective date must be on or after the previous revision's effective date' and gives that previous date.

## Duplicate revision number refused

Lines 678-689

Asked as: revision number already used; same revision twice; revision exists already; duplicate revision number

Turbo refuses a revision when the sheet already has that revision number. The message is 'this rate sheet already has this revision'.

## Rate sheet names must be unique

Lines 690-705

Asked as: rate sheet name taken; duplicate sheet name; name already used; same name different case

A new rate sheet cannot take a name that another sheet already has, in any letter case. A request's proposed rates hold their name too. Several sheets may have no name.

## New rate sheet cannot duplicate an active sheet's rates

Lines 707-716

Asked as: same rates as active sheet; duplicate rates on save; rates match another sheet; save blocked identical rates

Turbo refuses to save a rate sheet whose rates are identical to another active sheet's. The other revisions of the sheet being revised are excluded, so a revision that changes only the effective date is allowed.

## A saved rate sheet starts inactive

Lines 718-764

Asked as: new sheet status after save; saved sheet inactive; partial save of sheet; sheet not active when saved

A new rate sheet or revision is saved as inactive. Turbo saves the sheet and all its entries in one transaction, so none is saved if one fails. A new sheet gets its code when it is saved.

## Duplicate role or rule error on entry save is reported by position

Lines 749-762

Asked as: duplicate role on save; entry position error; entries error when creating; sheet not saved entry error

If saving an entry fails on a unique role or on a validation rule while a sheet is created, Turbo refuses the whole request. It names the entry's position (entries.N.field). No sheet is saved.

## Rate sheet creation conflict and error responses

Lines 769-791

Asked as: code and revision exists; rate sheet conflict; sheet already exists error; name conflict on create

When the code and revision already exist, Turbo refuses with 'a rate sheet with this code and revision already exists'. A name already held also gives a conflict. Other validation errors give 'Validation error'.

## Rate sheet creation reply

Lines 793-799

Asked as: created sheet reply; what comes back after create; new sheet response; entries count returned

A created rate sheet returns its id, code, name, revision and the number of entries created.

## Compare rate sheets result

Lines 837-881

Asked as: compare rate sheets result; check rates before saving; which sheets match; compare shows close sheets

The comparison returns the exact matches, which a save or activation would block, and a few close sheets as information. It changes nothing. It leaves out the sheet being revised, found by code, or by name if no code is sent.

## Compare rate sheets needs a claim

Lines 844-857

Asked as: can't compare rate sheets; compare permission denied; who can compare rates; compare needs claim

Only a person with the job, rate_sheet_revise or admin claim can compare unsaved entries with the active rate sheets. Otherwise the message is 'you do not have permission to compare rate sheets'.

## Compare ignores the revised sheet's own revisions

Lines 864-875

Asked as: compare includes own revisions; revised sheet in compare; compare same sheet matches; compare for new sheet

When the compare request names a sheet being revised by code or name, Turbo leaves that sheet's code out of the comparison. For a new sheet, it compares with all active sheets.

## Revision lookup falls back to the sheet name

Lines 884-904

Asked as: find sheet by name; revision without code; no code no name; which sheet gets revised

To find the sheet a revision or compare request revises, Turbo uses the code and takes the latest revision of that code. When no code is sent, it finds the sheet by exact name and uses that sheet's code. With neither code nor name, or when nothing matches, there is no sheet to revise.
