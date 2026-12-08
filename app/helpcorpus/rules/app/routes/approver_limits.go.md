<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/routes/approver_limits.go","sha256":"97907c03fce81f43c1b923e5ab7ca9ef6ea63192c69ab8a320edb17ba905c64b","model":"claude-sonnet-5-5"} -->

# Rules in app/routes/approver_limits.go

## Project approval limit must be a number and is required

Lines 105-130

Asked as: project limit not a number; project limit blank error; max value required; project approver limit missing; approval limit text value

When HR saves a project approval limit, a value that is not a number is refused with 'The project approval limit must be a number.' A missing or null value is refused with 'A project approver needs a project approval limit.' Both errors are on max_value.

## Only HR can change approval limits; admin can only view

Lines 132-145

Asked as: admin cannot change limits; admin can only view limits; who can edit approval limits; permission to set limits; limits read only for admin

HR (the hr claim) can set or remove PO approver limits and project approval limits. Admin (the admin claim) can view limits but not change them. Anyone else is refused with 'you do not have permission to ...' plus the action, such as 'set PO approver limits'.

## Who can view a person's approval limits

Lines 147-151

Asked as: who can see approval limits; can't view someone's limits; see another person's limits; view limits permission denied

HR (the hr claim) or admin (the admin claim) can view a person's approval limits. Anyone else gets the message "you do not have permission to view approval limits".

## Viewing limits fails for an unknown person

Lines 152-155

Asked as: limits for nonexistent user; person not found viewing limits; limits lookup user missing; view limits unknown person

When HR or admin views approval limits for a person who does not exist, Turbo refuses with 'person not found'.

## Only HR can save PO approver limits

Lines 164-168

Asked as: admin can't save PO limits; PO limits permission denied; save PO approver limits no access; who can set PO limits

Saving a person's PO approver limits and divisions needs the HR claim (hr). Without it Turbo refuses with 'you do not have permission to set PO approver limits'. Admin cannot save them.

## Unreadable request body is refused

Lines 171-176

Asked as: invalid request body; limit save bad json; request body won't parse; limit request unreadable

If the body of a PO or project limit save cannot be read, Turbo answers 'invalid request body' (code invalid_request_body).

## Each limit save runs in one transaction

Lines 178-188

Asked as: limit save half done; changes rolled back limits; partial limit save; save failed nothing kept; limits transaction failed

A PO or project limit save, with its claim creation, and a removal each run in a single transaction. If any step fails, nothing is kept. The response is the person's limits after the change.

## Only HR can save project approval limits

Lines 193-197

Asked as: can't set project limit; project limit permission denied; admin project limit refused; who can save project limit

Saving a person's project approval limit needs the HR claim (hr). Without it Turbo refuses with 'you do not have permission to set project approval limits'. Admin cannot save it.

## HR removes an approver by deleting the claim

Lines 225-258

Asked as: remove approver limits record; take away approver role; delete approver claim; remove approver from person

When HR removes a PO approver or a project approver, Turbo deletes the person's claim assignment, and the limits record goes with it. If the person does not hold that claim, Turbo refuses with 'this person is not an approver' ('This person has no <claim> limits to remove.').

## Only HR can remove an approver

Lines 225-229

Asked as: admin remove approver; who can remove approver; can't remove PO approver; remove project approver refused

Removing a person as a PO approver or project approver needs the HR claim (hr). Without it Turbo refuses with 'you do not have permission to remove approvers'. Admin cannot remove approvers.

## Removing an approver who does not hold the claim is refused

Lines 233-245

Asked as: no limits to remove; remove approver not an approver; person has no PO limits; nothing to remove approver

If the person has no assignment of the claim, Turbo refuses the removal with 'this person is not an approver'. The field message says 'This person has no <claim name> limits to remove.'

## Saving PO approver limits: each limit must be zero or more

Lines 260-273

Asked as: negative approval limit; limit below zero; minus amount in limit; limit must be zero or more

When HR saves PO approver limits, each of the six limits (max_amount, project_max, sponsorship_max, staff_and_social_max, media_and_event_max, computer_max) must be zero or more. A negative value, or a value that is not a finite number, is refused with 'A limit must be zero or more.' on that field. Zero is allowed.

## Saving PO limits makes the person a PO approver

Lines 275-292

Asked as: give PO approver role; set PO limits for new approver; make someone PO approver; PO approver added with limits

Saving PO approver limits for a person who has no PO approver claim (po_approver) creates the claim assignment and the limits record in one transaction. A person who already has it gets the limits updated. The person must exist, or Turbo refuses with 'person not found'.

## PO approver divisions default to none and are checked

Lines 293-313

Asked as: PO approver divisions empty; divisions not saved; duplicate division error; division check failed on save

When HR saves PO approver limits and sends no divisions, Turbo saves an empty division list. Turbo then runs the same division and duplicate checks that the collection's request hook runs (ProcessPOApproverProps). A failed check refuses the save.

## Project limit must be a number message

Lines 321-322

Asked as: project limit typed as text; non numeric project limit; project limit string value; project limit not a JSON number

A project limit that is not a JSON number is refused with 'The project approval limit must be a number.' (code invalid).

## Project limit required message

Lines 323-325

Asked as: project limit left blank; null project limit; missing max value project; project limit required error

A project limit request that leaves out max_value or sends null is refused with 'A project approver needs a project approval limit.' (code required).

## Saving a project limit makes the person a project approver

Lines 327-344

Asked as: make someone project approver; add project authorization; new project approver limit; project authorization claim assigned

Saving a project approval limit for a person who has no project authorization claim creates the claim assignment and the limit record together. An existing record gets its max_value updated. Saving the same value as the current one changes nothing.

## Project limit save refuses an unchanged value silently

Lines 341-343

Asked as: same limit saved nothing; limit not updating same value; project limit no change; saved but nothing changed

When the person already has a project limit equal to the new value, Turbo saves nothing and reports success. A new person's limit is always saved.

## Project limit refusals show as max_value errors

Lines 345-358

Asked as: error on max value field; project limit validation message; invalid max_value error; project approval limit validation error

When the check on the project approval limit refuses the value on save, Turbo shows the refusal message as an 'invalid' error on max_value under 'project approval limit validation error'. A field validation error on max_value is shown the same way.

## Saving limits for an unknown person is refused

Lines 371-399

Asked as: save limit unknown user id; limit for deleted user; user id not found limit; limit save person missing

Saving a PO or project limit for a user id that does not exist fails with 'person not found'. Turbo checks this before it creates any claim.

## Saving a limit gives the claim if the person lacks it

Lines 394-419

Asked as: claim added when saving limit; limit saved but claim missing; limit assigns claim automatically; claim created with limit

When the person has no assignment of the claim, Turbo creates it as part of saving the limit. It finds the claim by name; the PO and project saves each use their own claim.

## Approval limits response shows only the claims held

Lines 421-466

Asked as: no PO approver section; limits section missing; why no project authorization section; has_limits false; empty divisions list

A person's limits show a PO approver section only if they hold the PO approver claim, and a project authorization section only if they hold that claim. A holder with no limits record shows has_limits (or has_limit) false and zero limits. Only old data can be in this state. PO divisions show as an empty list when none are set.

## Limit-driven claims cannot be given or removed as plain claims

Lines 479-508

Asked as: can't add po_approver claim; remove project authorization claim; claim given by limits; plain claim change refused; add approver claim directly

The PO approver and project authorization claims are given and removed only by setting or removing approval limits. A plain claim change for either is refused with '<claim> is given and removed by setting approval limits, not as a claim.'
