package routes

import (
	"strings"
	"testing"
	"tybalt/internal/testseed"
)

// Requests and value changes check only their divisions. Hours are no longer
// taken (issue #219), so a division needs no hours to pass.
func TestRequestAllocationsCheckDivisionsOnly(t *testing.T) {
	app := testseed.NewSeededTestApp(t)
	defer app.Cleanup()
	if err := validateRequestAllocationInputs(app, []JobAllocationUpdate{{Division: "fy4i9poneukvq9u"}}, true); err != nil {
		t.Fatalf("active division rejected: %v", err)
	}
	err := validateRequestAllocationInputs(app, []JobAllocationUpdate{{Division: "2rrfy6m2c8hazjy"}}, true)
	if err == nil || !strings.Contains(err.Error(), "active division") {
		t.Fatalf("inactive division accepted: %v", err)
	}
	if err = validateRequestAllocationInputs(app, nil, true); err == nil {
		t.Fatal("a request with no divisions passed")
	}
}
