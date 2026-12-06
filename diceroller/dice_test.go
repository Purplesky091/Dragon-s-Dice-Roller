package diceroller

import (
	"slices"
	"strings"
	"testing"
)

// rollIterations is how many times randomized tests roll, to give the
// random number generator a fair chance to hit edge values.
const rollIterations = 500

func TestRandRange(t *testing.T) {
	tests := []struct {
		name     string
		min, max int
	}{
		{"single value", 1, 1},
		{"d6 range", 1, 6},
		{"offset range", 5, 10},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			seen := make(map[int]bool)
			for range rollIterations {
				got := randRange(tc.min, tc.max)
				if got < tc.min || got > tc.max {
					t.Fatalf("randRange(%d, %d) = %d, out of range", tc.min, tc.max, got)
				}
				seen[got] = true
			}
			// Every value in a small range should show up across many rolls.
			if want := tc.max - tc.min + 1; len(seen) != want {
				t.Errorf("randRange(%d, %d) produced %d distinct values, want %d", tc.min, tc.max, len(seen), want)
			}
		})
	}
}

func TestNewDice_Valid(t *testing.T) {
	tests := []struct {
		input      string
		wantString string
		wantCount  int
		wantFaces  int
	}{
		{"d20", "1d20", 1, 20},
		{"2d6", "2d6", 2, 6},
		{"1d1", "1d1", 1, 1},
		{"02d06", "2d6", 2, 6}, // leading zeros are accepted and normalized
		{"1000d1000", "1000d1000", 1000, 1000},
		{"4d6kh3", "4d6kh3", 4, 6},
		{"4d6kl3", "4d6kl3", 4, 6},
		{"4d6dh1", "4d6dh1", 4, 6},
		{"4d6dl1", "4d6dl1", 4, 6},
		{"2d20kh", "2d20kh1", 2, 20},                       // keep/drop count defaults to 1
		{"d6kh", "1d6", 1, 6},                              // keeping the only die is the same as a plain roll
		{"4d6kh4", "4d6", 4, 6},                            // keeping all dice is the same as a plain roll
		{"4d6kl4", "4d6", 4, 6},                            // same for keep lowest
		{"5d6dl4", "5d6dl4", 5, 6},                         // dropping all but one die is allowed
		{"001000d1000kh999", "1000d1000kh999", 1000, 1000}, // exactly 16 chars, the max length
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			dice, err := NewDice(tc.input)
			if err != nil {
				t.Fatalf("NewDice(%q) unexpected error: %v", tc.input, err)
			}
			if dice.count != tc.wantCount {
				t.Errorf("count = %d, want %d", dice.count, tc.wantCount)
			}
			if dice.faces != tc.wantFaces {
				t.Errorf("faces = %d, want %d", dice.faces, tc.wantFaces)
			}
			if got := dice.String(); got != tc.wantString {
				t.Errorf("String() = %q, want %q", got, tc.wantString)
			}
		})
	}
}

func TestNewDice_PostActionType(t *testing.T) {
	tests := []struct {
		input string
		want  PostAction
	}{
		{"2d6", nil},
		{"4d6kh3", KeepHighest{keepCount: 3}},
		{"4d6kl2", KeepLowest{keepCount: 2}},
		{"4d6dh1", DropHighest{dropCount: 1}},
		{"4d6dl1", DropLowest{dropCount: 1}},
		{"3d6dl", DropLowest{dropCount: 1}},
		// Keeping every die is a no-op, so no post action is stored.
		{"4d6kh4", nil},
		{"4d6kl4", nil},
		{"d6kh", nil},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			dice, err := NewDice(tc.input)
			if err != nil {
				t.Fatalf("NewDice(%q) unexpected error: %v", tc.input, err)
			}
			if dice.postAction != tc.want {
				t.Errorf("postAction = %#v, want %#v", dice.postAction, tc.want)
			}
		})
	}
}

func TestNewDice_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr string // substring expected in the error message
	}{
		{"empty", "", "isn't a valid dice"},
		{"garbage", "abc", "isn't a valid dice"},
		{"no d", "6", "isn't a valid dice"},
		{"only d", "d", "isn't a valid dice"},
		{"missing faces", "2d", "isn't a valid dice"},
		{"uppercase D", "2D6", "isn't a valid dice"},
		{"whitespace", " 2d6", "isn't a valid dice"},
		{"negative count", "-1d6", "isn't a valid dice"},
		{"unknown modifier", "2d6xx1", "isn't a valid dice"},
		{"trailing junk", "2d6+1", "isn't a valid dice"},
		{"zero dice", "0d6", "greater than 0"},
		{"zero faces", "2d0", "d0"},
		{"too many dice", "1001d6", "too high"},
		{"too many faces", "1d1001", "Max is d1000"},
		{"keep more than rolled", "2d6kh3", "Cannot keep/drop"},
		{"drop more than rolled", "1d6dl2", "Cannot keep/drop"},
		{"keep highest zero", "2d6kh0", "at least one"},
		{"keep lowest zero", "2d6kl0", "at least one"},
		{"drop highest zero", "2d6dh0", "at least one"},
		{"drop lowest zero", "2d6dl0", "at least one"},
		{"zero with leading zeros", "2d6kh00", "at least one"},
		{"drop highest all", "4d6dh4", "Cannot drop all"},
		{"drop lowest all", "4d6dl4", "Cannot drop all"},
		{"drop all with default count", "d6dl", "Cannot drop all"}, // count defaults to 1, and there's only 1 die
		{"drop all at max dice", "1000d6dh1000", "Cannot drop all"},
		{"too long", "001000d1000kh1000", "too long"}, // 17 chars, one past the max
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewDice(tc.input)
			if err == nil {
				t.Fatalf("NewDice(%q) expected error, got nil", tc.input)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("NewDice(%q) error = %q, want it to contain %q", tc.input, err.Error(), tc.wantErr)
			}
		})
	}
}

func TestDiceRoll_NoPostAction(t *testing.T) {
	dice := mustNewDice(t, "3d6")

	for range rollIterations {
		roll := dice.Roll()

		if len(roll.rolls) != 3 {
			t.Fatalf("got %d rolls, want 3", len(roll.rolls))
		}
		if roll.dropped != nil {
			t.Fatalf("dropped = %v, want nil when there is no keep/drop", roll.dropped)
		}
		for _, r := range roll.rolls {
			if r < 1 || r > 6 {
				t.Fatalf("roll %d out of range 1-6", r)
			}
		}
		if want := sum(roll.rolls); roll.result != want {
			t.Fatalf("result = %d, want sum of rolls %d", roll.result, want)
		}
	}
}

func TestDiceRoll_SingleFace(t *testing.T) {
	// A d1 is deterministic, so the exact result can be checked.
	roll := mustNewDice(t, "5d1").Roll()

	if roll.result != 5 {
		t.Errorf("5d1 result = %d, want 5", roll.result)
	}
	if !slices.Equal(roll.rolls, []int{1, 1, 1, 1, 1}) {
		t.Errorf("5d1 rolls = %v, want [1 1 1 1 1]", roll.rolls)
	}
}

func TestDiceRoll_WithPostAction(t *testing.T) {
	tests := []struct {
		input       string
		wantKept    int
		wantDropped int
		// keptHigh is true when every kept die must be >= every dropped die
		// (kh/dl), and false when every kept die must be <= every dropped die (kl/dh).
		keptHigh bool
	}{
		{"4d6kh3", 3, 1, true},
		{"4d6dl1", 3, 1, true},
		{"4d6kl3", 3, 1, false},
		{"4d6dh1", 3, 1, false},
		{"2d20kh", 1, 1, true},
		{"2d20kl", 1, 1, false},
		{"5d6kh5", 5, 0, true}, // keeping all dice: nothing is dropped
		{"5d6kl5", 5, 0, false},
		{"5d6dl4", 1, 4, true}, // dropping all but one die
		{"5d6dh4", 1, 4, false},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			dice := mustNewDice(t, tc.input)

			for range rollIterations {
				roll := dice.Roll()

				if len(roll.rolls) != tc.wantKept {
					t.Fatalf("kept %d dice, want %d (rolls=%v)", len(roll.rolls), tc.wantKept, roll.rolls)
				}
				if len(roll.dropped) != tc.wantDropped {
					t.Fatalf("dropped %d dice, want %d (dropped=%v)", len(roll.dropped), tc.wantDropped, roll.dropped)
				}
				if want := sum(roll.rolls); roll.result != want {
					t.Fatalf("result = %d, want sum of kept dice %d", roll.result, want)
				}
				if len(roll.rolls) == 0 || len(roll.dropped) == 0 {
					continue
				}

				if tc.keptHigh && slices.Min(roll.rolls) < slices.Max(roll.dropped) {
					t.Fatalf("kept %v contains a die lower than dropped %v", roll.rolls, roll.dropped)
				}
				if !tc.keptHigh && slices.Max(roll.rolls) > slices.Min(roll.dropped) {
					t.Fatalf("kept %v contains a die higher than dropped %v", roll.rolls, roll.dropped)
				}
			}
		})
	}
}

func mustNewDice(t *testing.T, input string) Dice {
	t.Helper()
	dice, err := NewDice(input)
	if err != nil {
		t.Fatalf("NewDice(%q) unexpected error: %v", input, err)
	}
	return dice
}

func sum(values []int) int {
	total := 0
	for _, v := range values {
		total += v
	}
	return total
}
