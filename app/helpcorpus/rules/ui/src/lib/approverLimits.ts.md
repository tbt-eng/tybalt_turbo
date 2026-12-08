<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/approverLimits.ts","sha256":"c5dec325dbd483620a51e9188733b2f3f33a8fa7183d5e841ae477d43cded9f3","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/approverLimits.ts

## PO approver and project authorization claims come from limits

Lines 3-14

Asked as: approver claim missing; po_approver claim; give approver rights; why no approver role; remove approver access

A person holds the PO approver claim (po_approver) or the project authorization claim (project_authorization) only while HR has set their limits. The server gives the claim with the first limit and takes it away when HR removes the approver. Nobody adds or removes these two claims by hand, so the claim pickers leave them out.

## PO approver limit fields and divisions

Lines 16-25

Asked as: approver spending caps; max amount per approver; approver division list; po limit fields; approver limit settings

A PO approver's limits are: max_amount, project_max, sponsorship_max, staff_and_social_max, media_and_event_max and computer_max. They also include a list of divisions.

## Who can view approver limits

Lines 27-41

Asked as: view someone's approval limits; who can see approver limits; load approver limits; approver limits not showing; see PO approver section

HR or an admin can load a person's approver limits. The result has a PO approver section and a project authorization section. A section is null when the person is not that kind of approver.

## Old approvers may have no limits record

Lines 27-33

Asked as: approver shows false; has_limits is false; approver with no limits; missing limits record; old approver data

A holder whose limits record is missing shows has_limits (PO approver) or has_limit (project authorization) as false. This is left over from old data.

## Only HR saves PO approver limits; saving makes an approver

Lines 43-49

Asked as: make someone PO approver; save approver limits; only HR edits limits; give PO approval rights; can't save approver limits

Only HR can save a person's PO approver limits. Saving limits for a person who has none makes them a PO approver.

## Project approver limit is one maximum value

Lines 51-56

Asked as: project approver maximum; max_value null; project authorization limit; set project approval cap; project approver number

A project authorization approver has one limit, max_value. HR can save it as a number or as null.

## Only HR removes an approver, with claim and limits

Lines 58-65

Asked as: delete an approver; take away approver access; remove approver and limits; approver still has claim; HR removes approver

Only HR can remove a PO approver or a project approver. Removing one removes the approver, their claim and their limits together.
