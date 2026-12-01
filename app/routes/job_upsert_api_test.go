package routes

import "testing"

func TestAllocationsDiffer(t *testing.T) {
	t.Parallel()

	base := []string{"div-a", "div-b"}

	tests := []struct {
		name     string
		existing []string
		incoming []JobAllocationUpdate
		wantDiff bool
	}{
		{
			name:     "same divisions different order",
			existing: base,
			incoming: []JobAllocationUpdate{{Division: "div-b"}, {Division: "div-a"}},
			wantDiff: false,
		},
		{
			name:     "division removed",
			existing: base,
			incoming: []JobAllocationUpdate{{Division: "div-a"}},
			wantDiff: true,
		},
		{
			name:     "division added",
			existing: base,
			incoming: []JobAllocationUpdate{{Division: "div-a"}, {Division: "div-b"}, {Division: "div-c"}},
			wantDiff: true,
		},
		{
			name:     "division swapped",
			existing: base,
			incoming: []JobAllocationUpdate{{Division: "div-a"}, {Division: "div-c"}},
			wantDiff: true,
		},
		{
			name:     "duplicate stored rows are normalized",
			existing: []string{"div-a", "div-a"},
			incoming: []JobAllocationUpdate{{Division: "div-a"}, {Division: "div-b"}},
			wantDiff: true,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := allocationsDiffer(tc.existing, tc.incoming)
			if got != tc.wantDiff {
				t.Fatalf("allocationsDiffer() = %v, want %v", got, tc.wantDiff)
			}
		})
	}
}
