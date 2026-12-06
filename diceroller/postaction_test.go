package diceroller

import (
	"slices"
	"testing"
)

func TestPostAction_String(t *testing.T) {
	tests := []struct {
		action PostAction
		want   string
	}{
		{KeepHighest{keepCount: 3}, "kh3"},
		{KeepLowest{keepCount: 1}, "kl1"},
		{DropHighest{dropCount: 2}, "dh2"},
		{DropLowest{dropCount: 10}, "dl10"},
	}

	for _, tc := range tests {
		t.Run(tc.want, func(t *testing.T) {
			stringer, ok := tc.action.(interface{ String() string })
			if !ok {
				t.Fatalf("%T does not implement String()", tc.action)
			}
			if got := stringer.String(); got != tc.want {
				t.Errorf("String() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPostAction_ApplyFilter(t *testing.T) {
	tests := []struct {
		name        string
		action      PostAction
		rolls       []int
		wantKept    []int
		wantDropped []int
	}{
		// Keep highest
		{"kh1", KeepHighest{keepCount: 1}, []int{2, 5, 3}, []int{5}, []int{2, 3}},
		{"kh2 keeps original order", KeepHighest{keepCount: 2}, []int{6, 1, 4, 2}, []int{6, 4}, []int{1, 2}},
		{"kh3 of 4d6", KeepHighest{keepCount: 3}, []int{3, 1, 6, 5}, []int{3, 6, 5}, []int{1}},
		{"kh all", KeepHighest{keepCount: 3}, []int{1, 2, 3}, []int{1, 2, 3}, []int{}},

		// Keep lowest
		{"kl1", KeepLowest{keepCount: 1}, []int{2, 5, 3}, []int{2}, []int{5, 3}},
		{"kl2 keeps original order", KeepLowest{keepCount: 2}, []int{6, 1, 4, 2}, []int{1, 2}, []int{6, 4}},
		{"kl all", KeepLowest{keepCount: 3}, []int{1, 2, 3}, []int{1, 2, 3}, []int{}},

		// Drop lowest
		{"dl1", DropLowest{dropCount: 1}, []int{3, 1, 6, 5}, []int{3, 6, 5}, []int{1}},
		{"dl2 keeps original order", DropLowest{dropCount: 2}, []int{6, 1, 4, 2}, []int{6, 4}, []int{1, 2}},
		{"dl all but one", DropLowest{dropCount: 3}, []int{2, 9, 4, 1}, []int{9}, []int{2, 4, 1}},

		// Drop highest
		{"dh1", DropHighest{dropCount: 1}, []int{3, 1, 6, 5}, []int{3, 1, 5}, []int{6}},
		{"dh2 keeps original order", DropHighest{dropCount: 2}, []int{6, 1, 4, 2}, []int{1, 2}, []int{6, 4}},
		{"dh all but one", DropHighest{dropCount: 3}, []int{2, 9, 4, 1}, []int{1}, []int{2, 9, 4}},

		// Ties: equal values are interchangeable, so only the values matter.
		{"kh with ties", KeepHighest{keepCount: 2}, []int{4, 4, 4}, []int{4, 4}, []int{4}},
		{"kl with ties", KeepLowest{keepCount: 1}, []int{2, 2, 5}, []int{2}, []int{2, 5}},
		{"dl with ties", DropLowest{dropCount: 1}, []int{1, 1, 6}, []int{1, 6}, []int{1}},
		{"dh with ties", DropHighest{dropCount: 2}, []int{6, 3, 6}, []int{3}, []int{6, 6}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := slices.Clone(tc.rolls)

			kept, dropped := tc.action.ApplyFilter(tc.rolls)

			if !slices.Equal(kept, tc.wantKept) {
				t.Errorf("kept = %v, want %v", kept, tc.wantKept)
			}
			if !slices.Equal(dropped, tc.wantDropped) {
				t.Errorf("dropped = %v, want %v", dropped, tc.wantDropped)
			}
			if !slices.Equal(tc.rolls, original) {
				t.Errorf("ApplyFilter modified its input: got %v, want %v", tc.rolls, original)
			}
		})
	}
}
