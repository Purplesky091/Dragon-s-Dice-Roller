package diceroller

import "testing"

func TestDiceRoll_String(t *testing.T) {
	tests := []struct {
		name string
		roll DiceRoll
		want string
	}{
		{"single roll", DiceRoll{result: 4, rolls: []int{4}}, "rolls:[4]\nsum:4"},
		{"multiple rolls", DiceRoll{result: 9, rolls: []int{2, 3, 4}}, "rolls:[2 3 4]\nsum:9"},
		{"dropped dice are not shown", DiceRoll{result: 11, rolls: []int{5, 6}, dropped: []int{1}}, "rolls:[5 6]\nsum:11"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.roll.String(); got != tc.want {
				t.Errorf("String() = %q, want %q", got, tc.want)
			}
		})
	}
}
