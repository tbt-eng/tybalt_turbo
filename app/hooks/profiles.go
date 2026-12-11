package hooks

import (
	"tybalt/utilities"

	validation "github.com/pocketbase/ozzo-validation/v4"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"
)

// submissionBlockFields change only through the submission block route
// (routes/submission_block.go), which validates them, moves pending items and
// records who set them. The profiles update rule refuses them too.
var submissionBlockFields = []string{
	"do_not_accept_submissions",
	"cover",
	"block_set_by",
	"block_set",
	"cover_set_by",
	"cover_set",
	"block_notice_sent",
}

// rejectSubmissionBlockWrites refuses a collection API create or update that
// sets or changes a submission block field.
func rejectSubmissionBlockWrites(record *core.Record) error {
	original := record.Original()
	for _, field := range submissionBlockFields {
		changed := false
		if record.IsNew() || original == nil {
			changed = !isZeroFieldValue(record.Get(field))
		} else {
			changed = record.GetString(field) != original.GetString(field)
		}
		if changed {
			return validation.Errors{
				field: validation.NewError("set_by_submission_block", "use the submission block controls to change this"),
			}
		}
	}
	return nil
}

func isZeroFieldValue(value any) bool {
	switch v := value.(type) {
	case nil:
		return true
	case bool:
		return !v
	case string:
		return v == ""
	case types.DateTime:
		return v.IsZero()
	}
	return false
}

// ProcessProfile enforces business rules for profile create/update.
func ProcessProfile(app core.App, e *core.RecordRequestEvent) error {
	if err := rejectSubmissionBlockWrites(e.Record); err != nil {
		return err
	}

	defaultDivision := e.Record.GetString("default_division")
	if err := EnsureActiveDivision(app, defaultDivision, "default_division"); err != nil {
		if ve, ok := err.(validation.Errors); ok {
			return validation.Errors(ve)
		}
		return err
	}

	// Validate that manager (and alternate_manager if provided) have the `tapr` claim
	// and are active users. UI restricts choices to the `managers` view (users with `tapr`),
	// but we enforce it here for correctness.
	managerUID := e.Record.GetString("manager")
	if managerUID != "" {
		// Check that manager is active
		active, err := utilities.IsUserActive(app, managerUID)
		if err != nil {
			return err
		}
		if !active {
			return validation.Errors{
				"manager": validation.NewError("manager_not_active", "manager must be an active user"),
			}
		}

		hasTapr, err := utilities.HasClaimByUserID(app, managerUID, "tapr")
		if err != nil {
			return err
		}
		if !hasTapr {
			return validation.Errors{
				"manager": validation.NewError("invalid_manager", "manager must have tapr claim"),
			}
		}
	}

	// alternate_manager is checked only when it is set or changed. It does
	// nothing on its own, and a person who doesn't approve time sheets can't
	// see it, so a stored value that has since gone inactive or lost tapr
	// must not stop the save of the rest of the profile. The submission
	// block checks the cover when the block is saved.
	alternateManagerUID := e.Record.GetString("alternate_manager")
	alternateManagerChanged := e.Record.IsNew() || e.Record.Original() == nil ||
		e.Record.Original().GetString("alternate_manager") != alternateManagerUID
	if alternateManagerUID != "" && alternateManagerChanged {
		// Check that alternate manager is active
		active, err := utilities.IsUserActive(app, alternateManagerUID)
		if err != nil {
			return err
		}
		if !active {
			return validation.Errors{
				"alternate_manager": validation.NewError("alternate_manager_not_active", "alternate manager must be an active user"),
			}
		}

		hasTapr, err := utilities.HasClaimByUserID(app, alternateManagerUID, "tapr")
		if err != nil {
			return err
		}
		if !hasTapr {
			return validation.Errors{
				"alternate_manager": validation.NewError("invalid_alternate_manager", "alternate manager must have tapr claim"),
			}
		}
	}

	return nil
}
