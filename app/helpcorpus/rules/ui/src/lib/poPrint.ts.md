<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"ui/src/lib/poPrint.ts","sha256":"c5593f29a53c2a02475180a229e4fa36c2b4651547995dca492ec3c19ba51f94","model":"claude-sonnet-5-5"} -->

# Rules in ui/src/lib/poPrint.ts

## Print limit depends on PO type

Lines 29-31

Asked as: print limit for cumulative PO; print limit recurring PO; limit less committed expenses; what amount limits printing

The print limit (print_max_amount) comes from the server. It is the PO total, or the amount per period for a Recurring PO. For a Cumulative PO it is the total less committed expenses. Printing does not change the PO or its approved amount.

## Printed amount must be a positive number with at most two decimals

Lines 49-53

Asked as: amount with commas refused; invalid printed amount; negative amount print; decimal places print amount

When Show authorized amount is ticked, the amount must be digits with an optional decimal part of one or two digits, and greater than zero. Otherwise Turbo shows "Enter an amount greater than zero with up to two decimal places." Negative numbers, commas and other text are refused.

## Printing needs an approved balance above zero

Lines 55-58

Asked as: cannot print PO zero balance; no approved balance print; print button greyed out; PO fully used cannot print

Turbo refuses to print when the print limit (print_max_amount) is missing, invalid or zero or less. It shows the message "No approved balance remains for printing." This check runs before the amount checks, whether or not showAmount is on.

## Printed PO shows no amount unless Show authorized amount is ticked

Lines 60-69

Asked as: hide amount on printed PO; vendor sees approved amount; print PO without amount; why no amount on print

A printed PO shows no amount by default (showAmount is false), so the vendor cannot see the approved ceiling. When showAmount is off, the amount and the plus tax and plus shipping boxes are ignored, and only the status and limit checks apply.

## Default print amount is the print limit

Lines 60-69

Asked as: amount field prefilled print; default print amount blank; show authorized amount default value; plus tax boxes unticked default

When a person ticks Show authorized amount, the amount field is pre-filled with the print limit in two decimals. It is blank if the limit is missing or zero or less. Both plus boxes start unticked.

## Only Active POs can be printed

Lines 71-72

Asked as: cannot print draft PO; print pending PO; PO not active print error; print closed purchase order

Turbo refuses to print a PO whose status is not Active. It shows the message "Only Active purchase orders can be printed."

## Printing needs an approved balance above zero (check)

Lines 73-74

Asked as: print check no balance left; PO has nothing left to print; print refused after status check; zero remaining print limit

The print check refuses a PO with no positive print limit. It shows "No approved balance remains for printing." It runs after the Active status check.

## Printed amount cannot exceed the print limit

Lines 79-79

Asked as: print amount too high; amount bigger than PO total; printed amount over limit; more than approved amount print

When the amount to print is above the print limit, Turbo shows "The amount to print exceeds the available approved amount." An amount equal to the limit passes this check.

## Plus tax or plus shipping needs an amount below the limit

Lines 80-82

Asked as: plus tax equals limit error; tax shipping no room print; lower amount for extra charges; additional charges print refused

If plus tax or plus shipping is ticked and the printed amount equals the print limit, Turbo refuses. It shows "Enter a lower amount to allow for the additional charges." Tax and shipping must come out of the allowance, which is the limit less the printed amount.

## Printed money format and currency fallback

Lines 86-94

Asked as: print currency missing; print defaults to CAD; how amounts format on print; en-CA print money format

Printed amounts use the en-CA format with the currency code and two decimals. If the PO has no currency, Turbo uses CAD.

## Printed amount text shows charges and period

Lines 96-109

Asked as: printed amount shows plus tax; recurring PO frequency on print; print text per period; amount wording on printed PO

The printed amount is shown in the PO's currency code, with two decimals. It adds " plus tax", " plus shipping" or " plus tax and shipping" for the boxes ticked. A Recurring PO adds " / " and its frequency, or "period" if the frequency is blank.

## Note says amount includes taxes and shipping when no plus box is ticked

Lines 111-115

Asked as: including taxes and shipping line; vendor adds tax on print; why line says including taxes; tax included printed note

When Show authorized amount is on and neither plus box is ticked, the print adds the line "Including applicable taxes and shipping". The vendor then does not add tax or shipping on top. The line does not print if an amount is hidden or a plus box is ticked.

## Warning states the allowance for tax and shipping

Lines 117-130

Asked as: warning about extra cost allowance; tax shipping warning print; new PO approval before extra cost; allowance warning message

When a plus box is ticked and the options are valid, Turbo warns that "Tax", "Shipping" or "Tax and shipping combined" must not exceed the allowance, which is the print limit less the printed amount. It adds " per period" for a Recurring PO. It says a new PO must be approved before authorizing the extra cost. No warning shows when the amount is hidden or no plus box is ticked.

## Acknowledgement is tied to the displayed terms and limit

Lines 132-144

Asked as: acknowledge warning again; changed amount need reacknowledge; warning checkbox reset print; must accept warning again

The person's acknowledgement of the warning is bound to the show-amount setting, amount, plus boxes, limit, currency, PO type and frequency. A change to any of them needs a new acknowledgement.

## Print link carries no amount when hidden

Lines 148-162

Asked as: print link contains amount; link options when amount hidden; print URL plus box values; acknowledged flag print link

When showAmount is off, the print link options carry no amount and both plus boxes are 0. Plus boxes count only when showAmount is on. The acknowledged flag is 1 only when a plus box is ticked.

## Print options in the link must be complete and valid

Lines 164-176

Asked as: invalid print options message; print options open again; broken print link options; duplicate print option error

If any print option appears in the link, each must appear exactly once, and the flags must be 0 or 1. Otherwise Turbo shows "Invalid print options. Open Print options again."

## Plus boxes need acknowledgement and an unchanged limit

Lines 177-194

Asked as: acknowledge additional charge warning; available amount has changed; invalid print limit message; print limit changed since options

With an amount shown and a plus box ticked, Turbo requires the warning acknowledged. Otherwise it shows "Acknowledge the additional-charge warning in Print options." If the limit in the link differs from the current limit, it shows "The available amount has changed. Open Print options again and review the warning." An invalid limit shows "Invalid print limit. Open Print options again."

## Print options are rechecked when the page opens

Lines 195-197

Asked as: print page refuses to print; checks rerun on print page; print blocked on open; print failed after options

After reading the options, Turbo runs the full print checks against the current PO. Any failure message is shown and the page does not print.

## Print page link holds only an opaque key

Lines 200-218

Asked as: print URL shows limit; print link key format; invalid print link message; print footer shows amount

The print page URL holds only a print key, so a browser print footer cannot show the limit. Options in the URL itself are refused with "Invalid print link. Open Print options again." The key must be a 36-character code of hex digits and dashes, or Turbo shows the same message.

## Print options missing from the tab are refused

Lines 214-222

Asked as: print options lost new tab; print options not available tab; print without saved options; default print options no amount

If the tab has no saved print options for the key, Turbo shows "Print options are not available in this tab. Open Print options again." With no print key, Turbo uses the default options, which show no amount.
