<!-- A model wrote this file from the source. Do not edit it: run `go run ./cmd/helprules` in app/. -->
<!-- helprules {"source":"app/utilities/scope_of_services.go","sha256":"765c03fcc36073f70ceae97598cc20a0fc20971ea6fb888cf4a078919855a53d","model":"claude-sonnet-5-5"} -->

# Rules in app/utilities/scope_of_services.go

## Scope of Services keeps spacing and indentation as typed

Lines 8-25

Asked as: indentation disappears in scope; spaces removed from scope text; keep columns aligned in scope; scope text loses alignment; fixed width box spacing

Turbo stores the Scope of Services of a purchase order or a project request as typed. It does not trim spaces at the start of a line, so staff can line text up in the fixed-width box. Only blank lines at the start and whitespace at the end change (NormalizeScopeOfServices).

## Scope of Services loses trailing whitespace when saved

Lines 13-13

Asked as: extra lines at bottom vanish; trailing spaces deleted on save; blank lines at end removed; scope text cut off at end; bottom of scope trimmed

Turbo removes all whitespace at the end of the Scope of Services, including spaces, tabs and blank lines. This applies to a purchase order or a project request.

## Scope of Services loses blank lines at the start

Lines 14-20

Asked as: empty lines at top vanish; leading blank lines disappear; first lines of scope deleted; spaces before first line gone; top of scope text removed

Turbo removes blank lines at the start of the Scope of Services. A line with only spaces or tabs counts as blank. Turbo stops at the first line that has text, and it keeps the spaces at the start of that line.

## Scope of Services with only whitespace is stored as empty

Lines 21-23

Asked as: scope with only spaces won't save; blank scope field saved as empty; only whitespace in scope; scope shows nothing after saving; scope tabs only saved empty

When the Scope of Services has only whitespace, Turbo stores it as an empty string. It counts as blank on a purchase order or a project request.
